# A sentinela: Lambda de segurança chamada 6 vezes por dia (a cada 4 h). Se a
# máquina do jogo estiver ligada com a API calada, avisa por e-mail; depois de
# 6 h assim, desliga com backup. Antes do plan/apply, compile o binário:
#   GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
#     -o infra/terraform/build/sentinela/bootstrap ./cmd/sentinela

locals {
  nome_sentinela = "pz-sentinela"
}

data "archive_file" "sentinela" {
  type        = "zip"
  source_file = "${path.module}/build/sentinela/bootstrap"
  output_path = "${path.module}/build/sentinela.zip"
}

resource "aws_iam_role" "sentinela" {
  name               = local.nome_sentinela
  assume_role_policy = data.aws_iam_policy_document.assumir_lambda.json
}

# Ver a máquina, mandar o comando de parar o jogo (com backup) pelo SSM e
# desligar SÓ a máquina do jogo. Não liga nada nem mexe em outra máquina.
data "aws_iam_policy_document" "sentinela" {
  statement {
    sid       = "VerEstado"
    actions   = ["ec2:DescribeInstances"]
    resources = ["*"]
  }
  statement {
    sid       = "DesligarSoAMaquinaDoJogo"
    actions   = ["ec2:StopInstances"]
    resources = [local.arn_instancia]
  }
  statement {
    sid     = "ComandosNaMaquinaDoJogo"
    actions = ["ssm:SendCommand"]
    resources = [
      local.arn_instancia,
      "arn:aws:ssm:${var.regiao}::document/AWS-RunShellScript",
    ]
  }
  statement {
    sid       = "LerResultadoDosComandos"
    actions   = ["ssm:GetCommandInvocation"]
    resources = ["*"]
  }
  statement {
    sid       = "EscreverOProprioLog"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.sentinela.arn}:*"]
  }
}

resource "aws_iam_role_policy" "sentinela" {
  name   = local.nome_sentinela
  role   = aws_iam_role.sentinela.id
  policy = data.aws_iam_policy_document.sentinela.json
}

resource "aws_cloudwatch_log_group" "sentinela" {
  name              = "/aws/lambda/${local.nome_sentinela}"
  retention_in_days = 7
}

resource "aws_lambda_function" "sentinela" {
  function_name    = local.nome_sentinela
  role             = aws_iam_role.sentinela.arn
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  filename         = data.archive_file.sentinela.output_path
  source_code_hash = data.archive_file.sentinela.output_base64sha256
  memory_size      = 128
  timeout          = 900 # o desligamento espera o backup terminar

  environment {
    variables = {
      PZ_INSTANCE_ID            = var.instancia_jogo_id
      SENTINELA_DOMINIO         = aws_cloudfront_distribution.painel.domain_name
      SENTINELA_DESLIGAR_DEPOIS = "6h"
    }
  }

  depends_on = [aws_cloudwatch_log_group.sentinela, aws_iam_role_policy.sentinela]
}

# Sem novas tentativas automáticas: um erro aqui é um aviso, não algo a repetir.
resource "aws_lambda_function_event_invoke_config" "sentinela" {
  function_name          = aws_lambda_function.sentinela.function_name
  maximum_retry_attempts = 0
}

# O agendador: 6 vezes por dia. Ele tem o próprio papel, que só pode chamar
# esta Lambda.
data "aws_iam_policy_document" "assumir_agendador" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["scheduler.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "agendador_sentinela" {
  name               = "${local.nome_sentinela}-agendador"
  assume_role_policy = data.aws_iam_policy_document.assumir_agendador.json
}

resource "aws_iam_role_policy" "agendador_sentinela" {
  name = "${local.nome_sentinela}-agendador"
  role = aws_iam_role.agendador_sentinela.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "lambda:InvokeFunction"
      Resource = aws_lambda_function.sentinela.arn
    }]
  })
}

resource "aws_scheduler_schedule" "sentinela" {
  name                = local.nome_sentinela
  schedule_expression = "rate(4 hours)"

  flexible_time_window {
    mode = "OFF"
  }

  target {
    arn      = aws_lambda_function.sentinela.arn
    role_arn = aws_iam_role.agendador_sentinela.arn

    retry_policy {
      maximum_retry_attempts = 0
    }
  }
}

# O aviso por e-mail: qualquer erro da sentinela (API calada, desligamento por
# segurança, falha) dispara o alarme. A AWS manda um e-mail de confirmação na
# primeira vez: é preciso clicar no link.
resource "aws_sns_topic" "alertas" {
  name = "pz-alertas"
}

resource "aws_sns_topic_subscription" "alertas_email" {
  topic_arn = aws_sns_topic.alertas.arn
  protocol  = "email"
  endpoint  = var.email_alertas
}

resource "aws_cloudwatch_metric_alarm" "sentinela" {
  alarm_name          = local.nome_sentinela
  alarm_description   = "A sentinela precisou de você: a API não responde com a máquina do jogo ligada (veja o log da Lambda pz-sentinela)."
  namespace           = "AWS/Lambda"
  metric_name         = "Errors"
  dimensions          = { FunctionName = aws_lambda_function.sentinela.function_name }
  statistic           = "Sum"
  period              = 300
  evaluation_periods  = 1
  threshold           = 1
  comparison_operator = "GreaterThanOrEqualToThreshold"
  treat_missing_data  = "notBreaching"
  alarm_actions       = [aws_sns_topic.alertas.arn]
}

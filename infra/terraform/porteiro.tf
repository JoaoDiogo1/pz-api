# O porteiro: função Lambda que mostra a página de "ligar o servidor" quando a
# máquina do jogo está desligada. Antes do plan/apply, compile o binário:
#   GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
#     -o infra/terraform/build/bootstrap ./cmd/porteiro

data "aws_caller_identity" "atual" {}

locals {
  nome_porteiro = "pz-porteiro"
  arn_instancia = "arn:aws:ec2:${var.regiao}:${data.aws_caller_identity.atual.account_id}:instance/${var.instancia_jogo_id}"
}

# O pacote da Lambda: um zip com o binário "bootstrap" (runtime provided.al2023).
data "archive_file" "porteiro" {
  type        = "zip"
  source_file = "${path.module}/build/bootstrap"
  output_path = "${path.module}/build/porteiro.zip"
}

# Quem a Lambda "é" na AWS: um papel que só a própria Lambda pode assumir.
data "aws_iam_policy_document" "assumir_lambda" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "porteiro" {
  name               = local.nome_porteiro
  assume_role_policy = data.aws_iam_policy_document.assumir_lambda.json
}

# O mínimo: ver o estado das máquinas (a AWS não deixa restringir o Describe)
# e LIGAR só a máquina do jogo. Nada de desligar, apagar ou mexer em outra.
data "aws_iam_policy_document" "porteiro" {
  statement {
    sid       = "VerEstado"
    actions   = ["ec2:DescribeInstances"]
    resources = ["*"]
  }
  statement {
    sid       = "LigarSoAMaquinaDoJogo"
    actions   = ["ec2:StartInstances"]
    resources = [local.arn_instancia]
  }
  statement {
    sid       = "EscreverOProprioLog"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.porteiro.arn}:*"]
  }
}

resource "aws_iam_role_policy" "porteiro" {
  name   = local.nome_porteiro
  role   = aws_iam_role.porteiro.id
  policy = data.aws_iam_policy_document.porteiro.json
}

# Logs por 7 dias só: o suficiente para investigar, sem acumular custo.
resource "aws_cloudwatch_log_group" "porteiro" {
  name              = "/aws/lambda/${local.nome_porteiro}"
  retention_in_days = 7
}

resource "aws_lambda_function" "porteiro" {
  function_name    = local.nome_porteiro
  role             = aws_iam_role.porteiro.arn
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  filename         = data.archive_file.porteiro.output_path
  source_code_hash = data.archive_file.porteiro.output_base64sha256
  memory_size      = 128
  timeout          = 10

  environment {
    variables = {
      PORTEIRO_SENHA_HASH     = var.porteiro_senha_hash
      PORTEIRO_SEGREDO_ORIGEM = random_password.segredo_origem.result
      PZ_INSTANCE_ID          = var.instancia_jogo_id
    }
  }

  depends_on = [aws_cloudwatch_log_group.porteiro, aws_iam_role_policy.porteiro]
}

# Endereço HTTPS público da Lambda. Na peça do CloudFront, ele passa a ficar
# atrás do CloudFront (e o acesso direto pode ser fechado).
resource "aws_lambda_function_url" "porteiro" {
  function_name      = aws_lambda_function.porteiro.function_name
  authorization_type = "NONE"
}

resource "aws_lambda_permission" "porteiro_url" {
  statement_id           = "PermitirFunctionUrlPublica"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.porteiro.function_name
  principal              = "*"
  function_url_auth_type = "NONE"
}

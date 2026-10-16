# A portaria: um endereço HTTPS único (xxxx.cloudfront.net). Com a máquina do
# jogo ligada, mostra o painel; desligada (ou subindo), mostra o porteiro.
# Nenhum recurso existente é gerenciado aqui: a máquina do jogo só é lida.

data "aws_instance" "jogo" {
  instance_id = var.instancia_jogo_id
}

data "aws_subnet" "jogo" {
  id = data.aws_instance.jogo.subnet_id
}

# Políticas prontas da AWS: nada de cache (tudo é dinâmico) e repassar tudo do
# visitante (cookies, parâmetros, cabeçalhos), menos o Host, que cada origem
# precisa receber com o próprio nome.
data "aws_cloudfront_cache_policy" "sem_cache" {
  name = "Managed-CachingDisabled"
}

data "aws_cloudfront_origin_request_policy" "tudo_menos_host" {
  name = "Managed-AllViewerExceptHostHeader"
}

locals {
  todos_os_metodos = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
  # Rotas que recebem POST e vão sempre para a API (o grupo com troca
  # automática só aceita GET, HEAD e OPTIONS).
  rotas_post_da_api = ["/login", "/logout", "/servidor/*"]
}

resource "aws_cloudfront_distribution" "painel" {
  enabled         = true
  comment         = "pz-api: painel (jogo ligado) ou porteiro (jogo desligado)"
  price_class     = "PriceClass_All" # inclui os pontos da América do Sul
  http_version    = "http2and3"
  is_ipv6_enabled = true

  # Origem 1: a API na máquina do jogo. Desistir rápido (1 tentativa, 2 s) faz
  # o porteiro aparecer logo quando a máquina está desligada.
  origin {
    origin_id           = "jogo"
    domain_name         = data.aws_instance.jogo.public_dns
    connection_attempts = 1
    connection_timeout  = 2

    # A senha combinada: sem ela a API responde 403 (segredo.tf).
    custom_header {
      name  = local.cabecalho_origem
      value = random_password.segredo_origem.result
    }

    custom_origin_config {
      http_port              = 8080
      https_port             = 443
      origin_protocol_policy = "http-only"
      origin_ssl_protocols   = ["TLSv1.2"]
      origin_read_timeout    = 30
    }
  }

  # Origem 2: o porteiro (Function URL da Lambda), sempre por HTTPS.
  origin {
    origin_id   = "porteiro"
    domain_name = "${aws_lambda_function_url.porteiro.url_id}.lambda-url.${var.regiao}.on.aws"

    custom_header {
      name  = local.cabecalho_origem
      value = random_password.segredo_origem.result
    }

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  # Tenta a API; se ela não responder (máquina desligada ou subindo), usa o
  # porteiro. Só 502 e 504 trocam de origem: os 500 e 503 da própria API
  # (ex.: "estatísticas ainda não disponíveis") chegam ao painel como são.
  origin_group {
    origin_id = "jogo-ou-porteiro"

    failover_criteria {
      status_codes = [502, 504]
    }
    member {
      origin_id = "jogo"
    }
    member {
      origin_id = "porteiro"
    }
  }

  default_cache_behavior {
    target_origin_id         = "jogo-ou-porteiro"
    viewer_protocol_policy   = "redirect-to-https"
    allowed_methods          = ["GET", "HEAD", "OPTIONS"]
    cached_methods           = ["GET", "HEAD"]
    cache_policy_id          = data.aws_cloudfront_cache_policy.sem_cache.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.tudo_menos_host.id
    compress                 = true
  }

  # O botão Ligar do porteiro.
  ordered_cache_behavior {
    path_pattern             = "/porteiro/*"
    target_origin_id         = "porteiro"
    viewer_protocol_policy   = "redirect-to-https"
    allowed_methods          = local.todos_os_metodos
    cached_methods           = ["GET", "HEAD"]
    cache_policy_id          = data.aws_cloudfront_cache_policy.sem_cache.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.tudo_menos_host.id
  }

  # Login, logout, ligar e desligar pelo painel: direto para a API.
  dynamic "ordered_cache_behavior" {
    for_each = local.rotas_post_da_api
    content {
      path_pattern             = ordered_cache_behavior.value
      target_origin_id         = "jogo"
      viewer_protocol_policy   = "redirect-to-https"
      allowed_methods          = local.todos_os_metodos
      cached_methods           = ["GET", "HEAD"]
      cache_policy_id          = data.aws_cloudfront_cache_policy.sem_cache.id
      origin_request_policy_id = data.aws_cloudfront_origin_request_policy.tudo_menos_host.id
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  # Certificado padrão do CloudFront: HTTPS de graça em xxxx.cloudfront.net.
  viewer_certificate {
    cloudfront_default_certificate = true
  }

  lifecycle {
    precondition {
      condition     = data.aws_instance.jogo.public_dns != ""
      error_message = "A máquina do jogo precisa de IP público fixo (Elastic IP) para o CloudFront encontrá-la."
    }
  }
}

# Grupo de segurança NOVO: libera a porta 8080 só para o CloudFront (a lista
# de endereços é mantida pela própria AWS). Fica num grupo próprio porque essa
# lista conta como dezenas de regras. Anexar à máquina do jogo é um passo
# manual, de propósito: o Terraform não mexe em recurso que já existe.
data "aws_ec2_managed_prefix_list" "cloudfront" {
  name = "com.amazonaws.global.cloudfront.origin-facing"
}

resource "aws_security_group" "cloudfront_para_api" {
  name        = "pz-api-cloudfront"
  description = "Porta 8080 da pz-api aberta so para o CloudFront"
  vpc_id      = data.aws_subnet.jogo.vpc_id
}

resource "aws_vpc_security_group_ingress_rule" "cloudfront_8080" {
  security_group_id = aws_security_group.cloudfront_para_api.id
  description       = "CloudFront para a pz-api"
  prefix_list_id    = data.aws_ec2_managed_prefix_list.cloudfront.id
  ip_protocol       = "tcp"
  from_port         = 8080
  to_port           = 8080
}

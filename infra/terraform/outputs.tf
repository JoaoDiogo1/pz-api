output "orcamento" {
  description = "Nome do orçamento criado no AWS Budgets."
  value       = aws_budgets_budget.mensal.name
}

output "porteiro_url" {
  description = "Endereço HTTPS do porteiro (antes do CloudFront)."
  value       = aws_lambda_function_url.porteiro.function_url
}

output "painel_endereco" {
  description = "Endereço do painel para os amigos (abra com https na frente)."
  value       = aws_cloudfront_distribution.painel.domain_name
}

output "grupo_seguranca_cloudfront" {
  description = "Anexe este grupo à máquina do jogo (EC2, Ações, Segurança, Alterar grupos de segurança, ADICIONAR sem remover os atuais)."
  value       = aws_security_group.cloudfront_para_api.id
}

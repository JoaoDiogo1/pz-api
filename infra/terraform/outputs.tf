output "orcamento" {
  description = "Nome do orçamento criado no AWS Budgets."
  value       = aws_budgets_budget.mensal.name
}

output "porteiro_url" {
  description = "Endereço HTTPS do porteiro (antes do CloudFront)."
  value       = aws_lambda_function_url.porteiro.function_url
}

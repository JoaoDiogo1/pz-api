output "orcamento" {
  description = "Nome do orçamento criado no AWS Budgets."
  value       = aws_budgets_budget.mensal.name
}

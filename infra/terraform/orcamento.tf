# Alerta de custo: a AWS manda e-mail antes (previsão) e depois (gasto real)
# de a conta do mês passar do limite. Os dois primeiros orçamentos da conta
# são gratuitos.
resource "aws_budgets_budget" "mensal" {
  name         = "pz-gasto-mensal"
  budget_type  = "COST"
  limit_amount = tostring(var.limite_mensal_usd)
  limit_unit   = "USD"
  time_unit    = "MONTHLY"

  # Aviso cedo: a previsão do mês já passa de 80% do limite.
  notification {
    comparison_operator        = "GREATER_THAN"
    threshold                  = 80
    threshold_type             = "PERCENTAGE"
    notification_type          = "FORECASTED"
    subscriber_email_addresses = [var.email_alertas]
  }

  # Aviso firme: o gasto real do mês já passou do limite.
  notification {
    comparison_operator        = "GREATER_THAN"
    threshold                  = 100
    threshold_type             = "PERCENTAGE"
    notification_type          = "ACTUAL"
    subscriber_email_addresses = [var.email_alertas]
  }
}

variable "regiao" {
  description = "Região da AWS onde ficam os recursos (a mesma do servidor do jogo)."
  type        = string
  default     = "sa-east-1"
}

variable "perfil_aws" {
  description = "Perfil do ~/.aws/credentials a usar. null = o padrão (ou AWS_PROFILE)."
  type        = string
  default     = null
}

variable "email_alertas" {
  description = "E-mail que recebe os alertas de custo. Fica só no terraform.tfvars (fora do Git)."
  type        = string
}

variable "limite_mensal_usd" {
  description = "Teto de gasto mensal, em dólares, para os alertas do AWS Budgets."
  type        = number
  default     = 10

  validation {
    condition     = var.limite_mensal_usd > 0
    error_message = "O limite mensal precisa ser maior que zero."
  }
}

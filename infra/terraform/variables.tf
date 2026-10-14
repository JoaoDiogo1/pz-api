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

variable "instancia_jogo_id" {
  description = "ID da instância EC2 do servidor do jogo (já existe; o Terraform só a referencia, nunca a gerencia)."
  type        = string

  validation {
    condition     = can(regex("^i-[0-9a-f]{8,17}$", var.instancia_jogo_id))
    error_message = "Use o ID da instância, que começa com i- seguido de letras e números."
  }
}

variable "porteiro_senha_hash" {
  description = "Hash bcrypt da senha de admin do porteiro (go run ./cmd/porteiro gerar-hash). Fica só no terraform.tfvars."
  type        = string
  sensitive   = true

  validation {
    condition     = can(regex("^\\$2[aby]\\$[0-9]{2}\\$.{53}$", var.porteiro_senha_hash))
    error_message = "Isso não parece um hash bcrypt. Gere com: go run ./cmd/porteiro gerar-hash."
  }
}

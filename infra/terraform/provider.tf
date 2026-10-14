provider "aws" {
  region  = var.regiao
  profile = var.perfil_aws

  # Toda coisa criada por este Terraform leva estas etiquetas. Assim fica fácil
  # separar, no console, o que é dele do que já existia (e que ele nunca toca).
  default_tags {
    tags = {
      Projeto       = "pz-api"
      GerenciadoPor = "terraform"
    }
  }
}

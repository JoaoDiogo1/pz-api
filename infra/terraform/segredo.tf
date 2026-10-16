# Cabeçalho secreto entre o CloudFront e as origens (API e porteiro).
#
# O grupo de segurança libera a porta 8080 para a lista de endereços de TODO o
# CloudFront: qualquer pessoa pode criar uma distribuição própria apontando
# para a nossa máquina. E o porteiro tem um endereço direto (Function URL) que
# não passa pelo CloudFront. Com este segredo, o nosso CloudFront acrescenta o
# cabeçalho X-Pz-Origem em todo pedido, e a API e o porteiro recusam (403)
# quem não o traz.
#
# O valor nasce aqui e fica só no estado do Terraform (fora do Git). A Lambda
# recebe pela variável de ambiente; o servidor, pelo /etc/pz-api.env
# (terraform output -raw segredo_origem).

locals {
  cabecalho_origem = "X-Pz-Origem" # o mesmo nome de origem.Cabecalho no Go
}

resource "random_password" "segredo_origem" {
  length  = 48
  special = false # só letras e números: viaja sem escape em cabeçalho e no .env
}

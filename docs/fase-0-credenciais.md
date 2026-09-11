## SSM habilitado

- Policy `AmazonSSMManagedInstanceCore` anexada à role `pz-backup-role`
- Agente já vinha instalado via snap (`amazon-ssm-agent`)
- Permissões de SSM adicionadas à `pz-api-policy` (versão 2)
- Execução remota validada: `send-command` + `get-command-invocation` sem SSH

### Armadilha encontrada

Anexar a policy não basta: o agente continua usando as credenciais da role em
cache e falha com `AccessDeniedException` em `ssm:UpdateInstanceInformation`,
entrando em espera de ~28 minutos antes de tentar de novo. Reiniciar apenas o
agente não resolve — o cache é do serviço de metadados da instância.
A solução foi reiniciar a instância (seguindo a sequência de parada do
`zomboid.service` e confirmação do backup).

Diagnóstico útil: `aws iam simulate-principal-policy` sobre a role confirma se a
permissão existe no IAM, separando "política errada" de "cache do agente".

## Dívida técnica assumida

1. A aplicação usa chave de acesso permanente, adequada ao desenvolvimento local.
   Na Fase 8, quando a API for hospedada em EC2, isso deve migrar para
   credenciais temporárias via role de instância.

2. `ssm:SendCommand` está com `Resource: "*"`. A ação aceita escopo, mas exige
   os ARNs da instância e do documento `AWS-RunShellScript` simultaneamente.
   Apertar na Fase 4, quando a API estiver usando de fato e der para testar.

3. A porta 22 continua aberta no security group. Fechar depois que a API estiver
   operando por SSM — o SSH é o plano B enquanto isso.
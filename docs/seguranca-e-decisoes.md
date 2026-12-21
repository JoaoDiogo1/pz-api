# Segurança e decisões

[← voltar](../README.md)

## Regras do projeto

1. **Nada que já funciona é alterado.** O serviço do jogo, o script de
   backup e a configuração do mundo continuaram iguais. Toda mudança no
   servidor começa com uma cópia de segurança do arquivo.
2. **Credenciais próprias e mínimas.** A aplicação nunca usa as credenciais
   pessoais do dono.
3. **Nenhuma credencial em código ou no Git.** Os segredos ficam em arquivo
   de ambiente com permissão 600 na máquina, no estado do Terraform (fora do
   Git) ou em variáveis da Lambda.
4. **O desligamento nunca pula o backup.**
5. **Sem execução livre de comandos pela interface.** Só operações
   pré-definidas.
6. **O Terraform não gerencia o que já existia.** A máquina, o bucket e os
   papéis antigos entram só como *data source*, apenas para leitura.
   `terraform destroy` não é comando deste projeto.

## Camadas de proteção

| Camada | Como |
|---|---|
| Rede | Abertas só as portas do jogo; a porta da API aceita só o CloudFront (*prefix list*); administração pelo SSM, sem depender de SSH |
| Origem | Cabeçalho secreto entre o CloudFront e as origens; quem não o traz recebe 403 |
| Login | Senhas com bcrypt; sessões em cookie `HttpOnly`/`Secure`; limite de tentativas por IP |
| Permissões | Cada rota marca se precisa de login ou de admin; a aba Personagem só para o dono, nem o admin vê a de outro |
| IAM | Um papel por peça (máquina, porteiro, sentinela), cada um com só as ações de que precisa |
| Serviço | Usuário de sistema sem shell; systemd com `ProtectSystem=strict`, `ProtectHome=read-only`, `NoNewPrivileges` e escrita liberada só nas pastas certas |
| Jogo | Servidor fechado (lista de jogadores); RCON só em `127.0.0.1` |
| Custos | Budget com alerta em 80% e 100%; desligamento por ociosidade; sentinela de reserva |

## Por que assim

- **Por que não deixar a máquina ligada direto?** Uma máquina de 16 GB
  ligada 24 h custa caro para um grupo que joga algumas horas por semana.
  Ligando só quando alguém joga, o custo acompanha o uso.
- **Por que CloudFront + Lambda, e não uma máquina pequena sempre ligada?**
  Uma máquina mínima custaria por volta de US$ 8 por mês. CloudFront, Lambda e
  EventBridge ficam dentro do nível gratuito com esse volume.
- **Por que systemd e não Docker na máquina do jogo?** O jogo já rodava com
  systemd. A API entrou como mais um serviço do mesmo jeito, sem mudar nada do
  que existia. O Docker ficou para o desenvolvimento.
- **Por que SQLite?** São 6 contas e um único servidor. Um arquivo só, sem
  serviço extra para manter, com cópia antes de cada atualização.
- **Por que ler arquivos do jogo em vez de um banco ou fila?** O mod roda
  dentro do jogo, que só consegue gravar arquivos na própria pasta. Arquivo
  JSON por linha é simples de gravar, de ler e de inspecionar à mão.

## Lições de operação

- **Esperar não é verificar.** Um `sleep` não prova que o backup terminou; a
  prova é a linha no log.
- **Duas camadas de firewall** (security group e ufw): liberar uma não
  libera a outra. Foi isso que travou o painel no primeiro dia na AWS.
- **O jogo reescreve o `.ini`** ao parar e ao subir. A configuração só se edita
  com o serviço parado, e precisa ser conferida depois do boot.
- **Um comando que desfaz trabalho** só vai marcado como "emergência", e todo
  comando de servidor checa se está na sessão certa antes de rodar.

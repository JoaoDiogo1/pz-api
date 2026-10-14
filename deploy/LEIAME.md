# Instalar a pz-api na máquina do jogo

Roteiro para o dia em que a AWS voltar. Nada aqui altera o `zomboid.service`,
o `pz-backup.sh` nem o mundo: a API só ganha um serviço próprio ao lado deles.

## 1. LOCAL: compilar para a máquina do jogo (Linux, x86-64)

```bash
cd ~/projetos/pz-api/frontend && npm run build && cd ..
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o pz-api ./cmd/pz-api
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o pzadmin ./cmd/pzadmin
```

## 2. Levar os binários até a máquina

A porta SSH fica fechada; o caminho é o bucket de backup, que a máquina já
alcança. Envie `pz-api`, `pzadmin`, `deploy/pz-api.service` e
`deploy/pz-api.env.exemplo` para uma pasta `deploy/` do bucket e, na máquina
(sessão do SSM), baixe para `/tmp`.

## 3. SERVIDOR: instalar

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin pzapi
sudo install -m 755 /tmp/pz-api /tmp/pzadmin /usr/local/bin/
sudo install -m 644 /tmp/pz-api.service /etc/systemd/system/pz-api.service
sudo install -m 600 /tmp/pz-api.env.exemplo /etc/pz-api.env
sudo nano /etc/pz-api.env   # preencher PZ_INSTANCE_ID, PZ_RCON_PASSWORD, PZ_LOG_USUARIOS
sudo systemctl daemon-reload
sudo systemctl enable --now pz-api
systemctl status pz-api --no-pager
```

Contas do painel (o banco fica em `/var/lib/pz-api`):

```bash
sudo -u pzapi env PZ_DB_PATH=/var/lib/pz-api/pz-api.db /usr/local/bin/pzadmin criar-usuario --username diogo --admin=true
```

## 4. Permissões na AWS (manual, conferir antes)

- O papel da máquina do jogo precisa, para a própria máquina: `ec2:DescribeInstances`,
  `ec2:StopInstances` e `ssm:SendCommand` / `ssm:GetCommandInvocation`
  (modelo em `infra/policies/`). Acrescentar uma política nova ao papel,
  sem mexer nas que fazem o backup funcionar.
- Anexar o grupo `pz-api-cloudfront` (saída do Terraform) à máquina, **sem remover** os atuais.

## 5. Conferir

- `journalctl -u pz-api -n 30 --no-pager` mostra "ligando o jogo ao iniciar" e "desligamento por ociosidade ativado".
- O endereço do CloudFront abre o painel com o jogo ligado e o porteiro com ele desligado.

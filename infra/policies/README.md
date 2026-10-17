# Políticas IAM

`pz-api-policy.json` é um **modelo**: `CONTA_ID` e `INSTANCIA_ID` são marcadores.
Os valores reais nunca entram no Git. Eles são preenchidos só na hora de aplicar,
num arquivo temporário fora do repositório.

## O que a política permite (usuário `pz-api-app`)

| Bloco | Ações | Onde |
|---|---|---|
| LerEstadoDeQualquerInstancia | `ec2:DescribeInstances`, `ec2:DescribeInstanceStatus` | `*` (a AWS não aceita restrição) |
| LigarDesligarSomenteOServidorDoJogo | `ec2:StartInstances`, `ec2:StopInstances` | só a instância do jogo |
| EnviarComandoSomenteAoServidorDoJogo | `ssm:SendCommand` | só a instância do jogo **e** só o documento `AWS-RunShellScript` |
| AcompanharComandosEAgenteSSM | `ssm:GetCommandInvocation`, `ssm:DescribeInstanceInformation` | `*` (a AWS não aceita restrição) |
| ConsultarGastoDaConta | `ce:GetCostAndUsage`, `ce:GetCostForecast` | `*` (a AWS não aceita restrição). Painel de admin, "Gasto do mês": cada chamada custa US$ 0,01, e a API chama no máximo 2 vezes por dia |

## Como aplicar

Rodar na máquina **local**, com o perfil **pessoal** (o `pz-api-app` não tem
permissão de IAM). `PZ_INSTANCE_ID` precisa estar definida (vem do `.env`).

1. Gerar o arquivo real, fora do Git:

```bash
   CONTA=$(aws sts get-caller-identity --query Account --output text)
   sed -e "s/CONTA_ID/$CONTA/g" -e "s/INSTANCIA_ID/$PZ_INSTANCE_ID/g" \
     infra/policies/pz-api-policy.json > /tmp/pz-api-policy.json
```

2. Trava contra marcador esquecido (precisa dar `0`) e conferir o JSON:

```bash
   grep -c 'CONTA_ID\|INSTANCIA_ID' /tmp/pz-api-policy.json
   python3 -m json.tool /tmp/pz-api-policy.json > /dev/null && echo "JSON valido"
```

3. Publicar como nova versão padrão da política gerenciada:

```bash
   aws iam create-policy-version \
     --policy-arn "arn:aws:iam::$CONTA:policy/pz-api-policy" \
     --policy-document file:///tmp/pz-api-policy.json \
     --set-as-default
```

   A AWS guarda no máximo 5 versões por política. Se der `LimitExceeded`, listar
   com `aws iam list-policy-versions` e apagar a versão mais antiga que não seja
   a padrão (`aws iam delete-policy-version`).

4. Testar sem executar nada (`simulate-principal-policy`), com a saída mascarada:

```bash
   aws iam simulate-principal-policy \
     --policy-source-arn "arn:aws:iam::$CONTA:user/pz-api-app" \
     --action-names ssm:SendCommand \
     --resource-arns \
       "arn:aws:ec2:sa-east-1:$CONTA:instance/$PZ_INSTANCE_ID" \
       "arn:aws:ssm:sa-east-1::document/AWS-RunShellScript" \
       "arn:aws:ssm:sa-east-1::document/AWS-RunPowerShellScript" \
     --output table | sed -E 's/[0-9]{12}/CONTA/g; s/i-[0-9a-f]{8,}/INSTANCIA/g'
```

   Esperado: instância do jogo e `AWS-RunShellScript` → `allowed`;
   `AWS-RunPowerShellScript` → `implicitDeny`.

5. Apagar o arquivo temporário:

```bash
   rm /tmp/pz-api-policy.json
```
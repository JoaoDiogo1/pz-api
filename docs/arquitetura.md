# Arquitetura

[← voltar](../README.md)

## Peças

| Peça | Onde roda | O que faz |
|---|---|---|
| **pz-api** | Máquina do jogo (EC2), serviço systemd próprio | API HTTP + painel embutido; liga, desliga e acompanha o jogo; lê logs e arquivos do mod; monta ranking e medalhas |
| **Servidor do jogo** | Mesma máquina, serviço systemd que já existia | Project Zomboid dedicado; ao parar, roda o script de backup para o S3 |
| **CloudFront** | Borda da AWS | Endereço único do painel; decide se o pedido vai para a API ou para o porteiro |
| **Porteiro** | Lambda (Go, ARM, `provided.al2023`) | Página de "servidor desligado" e botão de ligar (só admin, com senha) |
| **Sentinela** | Lambda chamada pelo EventBridge Scheduler a cada 4 h | Rede de segurança: se a máquina ficou ligada e a API não responde, avisa por e-mail e, depois de muitas horas, desliga com backup |
| **S3** | Bucket privado | Backups do mundo (retenção dos 15 mais recentes) e entrega de binários na implantação |
| **Budget + SNS** | AWS Budgets | Alerta por e-mail em 80% e 100% do limite mensal |
| **pzadmin / pzctl** | Linha de comando | Contas do painel; operações de manutenção |

## Ligar

```mermaid
sequenceDiagram
    participant A as Admin
    participant CF as CloudFront
    participant P as Porteiro (Lambda)
    participant E as EC2
    participant API as pz-api
    participant J as Jogo
    A->>CF: abre o painel
    CF->>P: máquina desligada (502/504 → failover)
    P-->>A: "servidor desligado" + botão Ligar
    A->>P: Ligar (senha de admin)
    P->>E: StartInstances
    E->>API: sobe com o sistema (systemd)
    API->>J: inicia o jogo e espera "SERVER STARTED"
    A->>CF: recarrega o painel
    CF->>API: agora a API responde
```

## Desligar (sempre com backup)

O desligamento é um **job assíncrono**: a API responde na hora ("comecei a
desligar") e o painel acompanha o progresso. Esperar não é verificar, então a
máquina só desliga quando o backup aparece como concluído no log.

```mermaid
sequenceDiagram
    participant API as pz-api
    participant J as Jogo (systemd)
    participant B as Script de backup
    participant S3 as S3
    participant E as EC2
    API->>J: parar o serviço
    J->>B: ExecStopPost
    B->>S3: envia o pacote do mundo e confere o tamanho
    B-->>API: "Backup concluído com sucesso" no log
    API->>E: StopInstances (só depois da linha no log)
```

Quem pede o desligamento:
- **o admin**, pelo painel;
- **a ociosidade**: 30 minutos sem nenhum jogador online, conferido pelo RCON;
- **a sentinela**, como último recurso, se a API caiu com a máquina ligada.

## CloudFront com plano B

- **Origem principal:** a API na máquina do jogo, porta 8080, só HTTP
  interno. A porta só aceita a lista de endereços do CloudFront (*prefix
  list* gerenciada pela AWS).
- **Origem reserva:** a Function URL do porteiro. O *origin group* troca para
  ela em **502/504**, quando a máquina está desligada.
- **Cabeçalho secreto:** o CloudFront acrescenta um cabeçalho com um valor
  gerado pelo Terraform, e a API e o porteiro recusam (403) quem não o traz.
  Assim, ninguém fala direto com a máquina nem com a Lambda, nem criando outra
  distribuição do CloudFront.
- **Sem cache** nas rotas da API (`CachingDisabled`), porque o status muda o
  tempo todo.

## Dentro da pz-api

```mermaid
flowchart TB
    subgraph Entrada
      H[http: rotas, sessões, limite de tentativas, origem]
    end
    subgraph Regras
      S[server: ligar/desligar] --> JB[jobs]
      O[ociosidade]
      R[ranking: pontos, medalhas, temporadas]
      P[ponte: arquivos do mod]
      ES[estatisticas + logjogo]
      PR[presenca: RCON]
      M[maquina: CPU/memória]
      C[custos]
    end
    subgraph Guardar
      ST[(SQLite: usuários, sessões, temporadas, condecorações, tags)]
      EV[eventos: histórico]
    end
    subgraph AWS
      AW[EC2 / SSM / Cost Explorer]
    end
    H --> S & R & P & ES & PR & M & C
    S --> AW
    R --> ST
    H --> ST
    H --> EV
```

- **Um binário só:** o painel React é compilado e embutido no executável Go.
  Implantar é copiar um arquivo e reiniciar o serviço.
- **Interfaces pequenas:** cada dependência externa (AWS, RCON, banco,
  arquivos) entra por uma interface. Os testes usam dublês e SQLite em pasta
  temporária, sem rede.
- **OpenAPI:** todas as rotas estão em `api/openapi.yaml`, e um teste falha se
  alguma rota não estiver documentada.

## Implantação

1. Compilação cruzada no notebook (`GOOS=linux GOARCH=amd64`) com o painel
   embutido.
2. O binário vai para uma pasta de entrega no S3. A porta SSH fica fechada,
   então o caminho é o bucket, que a máquina já alcança.
3. Instalação por **sessão do SSM** (sem SSH): baixa, confere a impressão
   SHA-256, guarda uma cópia da versão anterior e do banco, instala e
   reinicia.
4. O serviço roda com o usuário de sistema `pzapi` e com endurecimento do
   systemd: `ProtectSystem=strict`, `ProtectHome=read-only`,
   `NoNewPrivileges`, e escrita liberada só nas pastas necessárias.

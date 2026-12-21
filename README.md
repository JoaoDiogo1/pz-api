# pz-api — painel e automação de um servidor de Project Zomboid na AWS

> Painel web e automação de um servidor de Project Zomboid na AWS, com API em Go, painel em React e mod em Lua. Esta página explica o que o projeto faz, como foi desenhado e por quê; o código está nas pastas deste repositório.

Um grupo de amigos joga **Project Zomboid** (Build 42, multiplayer) num
servidor próprio na AWS. Antes, ligar, desligar, fazer backup e administrar
tudo era feito à mão, com AWS CLI e SSH, e a máquina ficava ligada mesmo sem
ninguém jogando.

O **pz-api** trocou isso por:

- um **painel web** com login, em que cada jogador vê o status do servidor,
  quem está online, o ranking, as medalhas e a ficha do próprio personagem;
- **automação do ciclo de vida:** a máquina liga quando alguém vai jogar e
  desliga sozinha quando fica vazia, sempre **depois de confirmar o backup**;
- uma arquitetura em que, **com o servidor desligado, a conta fica perto de
  zero**: as peças que ficam sempre de pé cabem no nível gratuito da AWS;
- um **mod do jogo**, o *PZ API Ponte*, que liga o jogo ao painel. Ele conta
  mortes, entrega medalhas automaticamente e mostra conquistas e tags em cima
  dos personagens.

![Classificação no painel (dados de exemplo)](docs/imagens/painel-classificacao.png)

## O projeto em uma imagem

```mermaid
flowchart LR
    J[Jogadores<br/>navegador] --> CF[CloudFront<br/>recepção sempre de pé]
    CF -- servidor ligado --> API[pz-api em Go<br/>na máquina do jogo]
    CF -- servidor desligado<br/>failover 502/504 --> PO[Porteiro<br/>Lambda em Go]
    PO -- botão Ligar<br/>só admin --> EC2[(EC2<br/>máquina do jogo)]
    API --> JOGO[Servidor Project Zomboid<br/>systemd]
    API -- RCON --> JOGO
    JOGO -- mod PZ API Ponte<br/>eventos e fichas --> API
    JOGO -- ao parar --> BK[(S3<br/>backups)]
    SE[Sentinela<br/>Lambda a cada 4 h] -. confere se ficou<br/>ligada sem ninguém .-> EC2
    BU[Budget + SNS] -. alerta de gasto .-> E[e-mail do admin]
    SE -. alarme .-> E
```

Funciona como um clube que só abre quando tem gente:
- **o salão** é a máquina do jogo (EC2). É a parte cara e só fica ligada
  enquanto alguém joga;
- **a recepção** é o CloudFront, que nunca fecha. Com o salão aberto, ela
  manda a pessoa para o painel; com o salão fechado, para o porteiro;
- **o porteiro** é uma Lambda que mostra "servidor desligado" e tem o botão
  de ligar, protegido por senha de admin;
- **o vigia** é a sentinela, que passa de 4 em 4 horas e fecha o salão se
  ele ficou aberto sem ninguém cuidando;
- **o cofre** é o S3 dos backups. O salão só fecha depois de guardar tudo
  nele.

Detalhes em [docs/arquitetura.md](docs/arquitetura.md).

## O que tem no painel

- **Servidor:** status do jogo, jogadores online, saúde da máquina (CPU e
  memória) para todos, e custo do mês só para o admin.
- **Ranking por temporada:**
  - classificação e pontos;
  - patentes (de Recém-chegado a Mito do Apocalipse);
  - recordes, linha do tempo e Hall da Fama;
  - desafio da semana.
- **76 medalhas:**
  - 16 conquistas, 18 trilhas (bronze, prata, ouro e diamante) e 12 especiais;
  - 16 heroicas e 14 sombrias, para premiar quem ajuda o grupo e quem é
    perigoso.
  - A maioria sai sozinha, pelo que o jogo registra. O admin pode dar ou
    retirar qualquer uma.
- **Ficha de cada jogador:** vidas, horas online, cidades visitadas, abates
  contados pelo servidor e uma vitrine de medalhas.
- **Aba Personagem**, visível só para o próprio jogador: estado, saúde (com
  uma silhueta do corpo), habilidades e equipamento, como na janela do jogo.
- **Tag no jogo:** cada jogador escolhe uma tag entre as que conquistou, e ela
  aparece em cima do personagem dentro do jogo.
- **Visual:** fundos em pixel art que mudam com o horário (amanhecer, chuva,
  sol, tempestade, noite, neve).

Detalhes em [docs/painel-e-medalhas.md](docs/painel-e-medalhas.md).

## O mod PZ API Ponte

Um mod em Lua, publicado na Steam Workshop, que roda no jogo de cada jogador e
no servidor:

- conta mortes de zumbis, corredores, NPCs e jogadores pelo **próprio
  servidor**, porque o contador do jogo infla no multiplayer;
- registra curativos, consertos, carros destruídos e perseguições;
- tira uma "foto" do personagem a cada minuto, para a ficha do painel;
- **mostra no jogo** a tag escolhida no painel, numa plaquinha com ícone em
  pixel art;
- anuncia **medalha nova** com uma faixa "CONQUISTA DESBLOQUEADA", os pontos
  ganhos, o som de subir de nível e uma mensagem no chat.

![Conquista anunciada dentro do jogo](docs/imagens/conquista-no-jogo.png)

Detalhes em [docs/mod-pz-api-ponte.md](docs/mod-pz-api-ponte.md).

## Tecnologias

| Parte | Tecnologia |
|---|---|
| API e CLIs | Go (`net/http`, `database/sql`), SQLite, AWS SDK for Go v2 |
| Painel | React, TypeScript, Vite, Tailwind CSS, embutido no binário Go |
| Infraestrutura | AWS: EC2, S3, SSM, CloudFront, Lambda (`provided.al2023`, ARM), EventBridge Scheduler, CloudWatch, SNS, Budgets, IAM |
| Infraestrutura como código | Terraform (só para os recursos novos do projeto) |
| Implantação | binário único com compilação cruzada, systemd com endurecimento, Docker multi-stage/distroless para desenvolvimento |
| Jogo | Project Zomboid Build 42 dedicado, RCON, mod em Lua (Kahlua) |
| Arte | Python + Pillow (fundos e ícones em pixel art gerados por script) |

Em números: ~19 mil linhas de Go em 25 pacotes, 64 arquivos de teste, ~4,6 mil
linhas de TypeScript, ~1,9 mil linhas de Lua no mod e 28 rotas HTTP
documentadas em OpenAPI.

## Decisões que guiaram o projeto

1. **Nada que já funciona é alterado.** O serviço do jogo, o script de
   backup e a configuração do mundo ficaram como estavam, e as peças novas
   foram encaixadas em volta. O Terraform só cria o que é novo; o que já
   existia ele apenas lê.
2. **Credenciais próprias e mínimas.** Cada peça tem o seu papel IAM, só com
   as ações de que precisa. Nenhuma credencial vai para o código ou para o Git.
3. **O desligamento nunca pula o backup.** Esperar não é verificar: a
   máquina só desliga depois que a linha "backup concluído" aparece no log.
4. **Sem execução livre de comandos pelo painel.** Só existem operações
   pré-definidas.
5. **Custo mínimo.** É o "scale to zero": a parte cara desliga sozinha.

Mais em [docs/seguranca-e-decisoes.md](docs/seguranca-e-decisoes.md).

## Linha do tempo

| Etapa | O que entrou |
|---|---|
| Fundação | Papéis IAM e políticas mínimas; nenhuma credencial pessoal na aplicação |
| API | Servidor HTTP em Go, login com bcrypt e sessões, contas por jogador (só o admin cria) |
| Ciclo de vida | Ligar e desligar com jobs assíncronos e confirmação de backup |
| Dados do jogo | Jogadores online via RCON, estatísticas lidas dos logs do jogo |
| Painel | React embutido no binário Go |
| Nuvem | CloudFront com failover, porteiro e sentinela em Lambda, orçamento, Terraform |
| Ranking | Temporadas, medalhas, condecorações heroicas e sombrias, fundos por horário |
| Mod | PZ API Ponte: abates oficiais, medalhas automáticas, aba Personagem, tags e conquistas no jogo |

## Sobre

Projeto pessoal de **Diogo Marques** ([@JoaoDiogo1](https://github.com/JoaoDiogo1)),
feito para aprender na prática DevOps, cloud e desenvolvimento de software com
um problema real: um servidor de jogo para um grupo de amigos, que precisa
ficar barato, seguro e fácil de usar.

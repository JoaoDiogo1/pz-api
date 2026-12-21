# Painel, ranking e medalhas

[← voltar](../README.md)

As imagens desta página usam **dados de exemplo**.

## Quem vê o quê

- **Todos os jogadores:** status do servidor, jogadores online, saúde da
  máquina, ranking, fichas, medalhas, recordes, linha do tempo e Hall da Fama.
- **Só o próprio jogador:** a aba *Personagem* da sua ficha e a escolha da sua
  tag no jogo.
- **Só o admin:**
  - ligar e desligar;
  - custo do mês;
  - temporadas;
  - dar e retirar medalhas;
  - personalizar o nome dos jogadores (cor, efeito, emojis, título);
  - histórico e diagnóstico.
- **Contas:** só o admin cria, pela linha de comando. Não existe cadastro
  aberto.

## Pontos e patentes

Os pontos de cada jogador vêm de várias parcelas:
- tempo de vida atual e maior vida;
- níveis de habilidade;
- títulos de especialista (ter o maior nível do grupo numa habilidade);
- medalhas e condecorações;
- cidades visitadas;
- desafios da semana;
- abates contados pelo servidor;
- e um desconto por morte.

O painel mostra a conta, parcela por parcela.

As patentes pedem pontos **e** um desafio:

| Patente | Pontos | Desafio |
|---|---|---|
| Recém-chegado | 0 | — |
| Sobrevivente | 50 | Sobreviver 12 h numa vida |
| Batedor | 120 | Somar 10 níveis de habilidade |
| Veterano | 250 | Uma vida de 72 h |
| Lenda | 450 | Ser especialista em 2 habilidades |
| Mito do Apocalipse | 700 | Uma vida de 168 h |

## As 76 medalhas

Cada medalha tem um ícone em pixel art, o mesmo no painel e no jogo.

![Ícones das medalhas](imagens/icones-das-medalhas.png)

### Conquistas (16)

Um checklist de marcos:
- **Tempo de vida:** 24 h, 72 h e 168 h numa vida; 48 h sem nenhuma morte
  (Intocável); voltar depois de morrer (Fênix).
- **Habilidades:** somar 10 níveis; 5 habilidades no nível 2; nível 7 numa
  habilidade; ser especialista.
- **Ofícios no nível 3:** carpintaria, primeiros socorros, mecânica,
  culinária e pontaria.
- **Condição física** no nível 7.

### Trilhas (18): bronze, prata, ouro e diamante

Valem 10, 25, 50 e 100 pontos. Só o nível mais alto de cada trilha conta.

| Grupo | Trilhas |
|---|---|
| Tempo | Sobrevivente (maior vida), Dedicado (horas online), Constante (dias seguidos) |
| Habilidades | Atirador, Combatente, Engenheiro, Médico de campo, Mateiro, Fazendeiro, Mecânico, Chef, Sombra |
| Mundo | Explorador (cidades visitadas) |
| Abates, contados pelo servidor | Matador (zumbis), Até o diabo tem medo (corredores), Caçador de NPCs, Caba macho (corpo a corpo), Pistoleiro (armas de fogo) |

### Especiais (12)

Campeão e Pódio (fim de temporada), Imortal, Turista em Louisville, Morreu
longe de casa, Coruja (jogar de madrugada), Maratonista (4 h seguidas),
Esquadrão (1 h com 3 amigos), Lobo solitário, Pau pra toda obra, e duas de
zoeira: Primeiro dia ruim e Colecionador de lápides.

### Condecorações heroicas (16) e sombrias (14)

São as medalhas de "como você joga". As **heroicas** premiam quem ajuda o
grupo; as **sombrias**, quem é perigoso ou se arrisca demais. Cada lado tem
raridades (comum, rara, épica e lendária) e algumas de zoeira, que não valem
ponto. Três épicas do mesmo lado dão a lendária: **Medalha de Honra** ou **A
Marca do Ceifador**.

![Condecorações (dados de exemplo)](imagens/painel-condecoracoes.png)

| Automáticas (o mod detecta) | Exemplo de regra |
|---|---|
| Olho de Águia | Matar com arma de fogo a 25+ tiles |
| Anjo da Guarda | Tratar outro jogador |
| Provedor | Guardar 30+ itens de comida, remédio ou munição na base |
| Mão na Graxa | Consertar ou instalar 5 peças de carro no dia |
| Herói | Matar um NPC que mirava um amigo |
| Muralha | 10 NPCs ou 40 zumbis em 1 hora |
| Piloto de Fuga | Dirigir 500 m com 2+ amigos no carro |
| Ceifador | Matar um jogador, ou 3 NPCs em 30 min |
| Banho de Sangue | 5 NPCs em 10 min |
| Roleta Russa | Matar com 15+ zumbis atrás |
| Caçador Noturno, Emboscador | Matar de noite sem lanterna; matar agachado |
| Adrenalina, Kamikaze | Matar com menos de 20% de vida; 10 mortes corpo a corpo em 1 min |
| Zoeiras | Fogo Amigo, Barbeiro, Isca de Zumbi, Traidor, Alvo Ambulante |

Algumas ficam **só com o admin**, porque o jogo não registra aquilo de forma
confiável ou porque é questão de julgamento de quem viu a cena: Sabotador,
Libertador, Líder de Esquadrão, Sobrevivente Impossível, Fujão, Mordido e de
Pé, Fantasma, Fora da Lei e Justiceiro.

As automáticas saem no máximo **uma vez por dia** de cada tipo, para ninguém
ficar farmando.

## A ficha e a aba Personagem

A ficha mostra:
- vidas, horas online, dias seguidos e cidades visitadas;
- os abates da temporada (zumbis, corredores, NPCs, jogadores, corpo a
  corpo, arma de fogo, atropelados);
- uma vitrine com as medalhas escolhidas.

A aba **Personagem** (só o dono vê) imita a janela do jogo:
- **Estado:** fome, sede, cansaço, pânico e outros;
- **Saúde:** silhueta do corpo com os ferimentos, curativos e a proteção das
  roupas contra mordida e arranhão;
- **Habilidades** e **equipamento**.

![Aba Personagem: saúde (dados de exemplo)](imagens/painel-personagem-saude.png)

## Tag no jogo

Cada jogador escolhe, entre as tags que já conquistou, a que aparece em cima
do personagem no jogo. Pode ser o título dado pelo admin, uma condecoração,
uma trilha, uma especial, o caminho (herói ou sombrio), um título de
especialista, a patente ou uma conquista. O admin pode escolher por qualquer
um. Sem escolha, vale a automática: o título do admin ou, se não houver, a
condecoração mais forte.

![Cartão da tag no painel](imagens/tag-no-painel.png)

# Mod PZ API Ponte

[← voltar](../README.md)

Mod de Project Zomboid (Build 42, testado na 42.21), em Lua, publicado na
Steam Workshop como item não listado. É a "ponte" entre o jogo e o painel: o
jogo conta o que acontece, e o painel devolve as tags e os avisos de medalha.

## Peças

| Arquivo | Roda em | Papel |
|---|---|---|
| `Comum.lua` | cliente e servidor | JSON, gravação de arquivos, diagnóstico e chamadas seguras à API do jogo |
| `Reporter.lua` (repórter) | jogo de cada jogador | Manda eventos (curativo, conserto, carro destruído, perseguição...) e, a cada minuto, a "foto" do personagem |
| `Carteiro.lua` (carteiro) | servidor | Confere e limpa o que chega, limita a quantidade por minuto, conta as mortes oficiais e grava os arquivos |
| `Vitrine.lua` (vitrine) | jogo de cada jogador | Desenha as tags e os anúncios de medalha em cima dos personagens |

## Fluxo dos dados

```mermaid
flowchart LR
    R[Repórter<br/>no jogo do jogador] -- sendClientCommand --> C[Carteiro<br/>no servidor]
    Z[Zumbi ou NPC morre<br/>OnZombieDead] --> C
    C -- pzapi_eventos.log<br/>uma linha JSON por evento --> A[pz-api]
    C -- pzapi_fotos.json<br/>ficha de cada jogador --> A
    A -- pzapi_painel.txt<br/>tags e medalhas novas --> C
    C -- sendServerCommand --> V[Vitrine<br/>no jogo de todos]
```

- **Mortes oficiais pelo servidor.** O contador do próprio jogo conta a mais
  no multiplayer. Num teste, marcou 48 zumbis quando foram mortos uns 10.
  Por isso a contagem que vale é a do servidor (`OnZombieDead` +
  `getAttackedBy`), e o repórter só manda os detalhes.
- **NPCs do A-Life** são zumbis com uma marca no `ModData`. O servidor separa
  zumbi, corredor e NPC e ainda grava se o NPC morto estava mirando outro
  jogador (é isso que dá a medalha Herói).
- **Nada é confiado sem conferir:** o nome do jogador vem sempre do
  servidor, os textos são cortados, os números são limitados e o que passa de
  240 eventos por minuto é descartado.

## O recado da API para o jogo

A cada 20 s a API grava `pzapi_painel.txt` na pasta do jogo, só em ASCII:

```
V|1|<gerado em, ms>
T|<jogador>|<tag>|<r>|<g>|<b>|<ícone>
A|<id>|<jogador>|<texto>|<r>|<g>|<b>|<chat 0/1>|<ícone>|<rótulo>|<força 1-4>|<pontos>
```

- O carteiro lê o arquivo a cada 30 s e espalha as tags, junto com o
  **perigo** da vida atual: [Perigoso], [Letal] e [Ceifador], contados por
  NPCs e jogadores mortos, e zerados quando o jogador morre.
- Cada aviso de medalha é anunciado **uma vez só**, e só com o jogador online.
- Na primeira leitura depois de instalar, o carteiro só aprende os avisos que
  já estavam no arquivo, para não anunciar tudo de uma vez.

## O que aparece no jogo

- **Tag:** plaquinha com fundo escuro, borda na cor da tag e o ícone, logo
  acima do nome, visível para quem está a até 20 tiles.
- **Medalha nova:**
  - faixa "CONQUISTA DESBLOQUEADA" no topo da tela de quem ganhou, com ícone
    grande, nome, raridade e **+N pontos**; a lendária pisca em dourado;
  - plaquinha que pula, brilha e solta faíscas em cima da cabeça, para quem
    está perto;
  - o som de subir de nível;
  - as raras para cima vão para o chat geral.

![Conquista no jogo](imagens/conquista-no-jogo.png)

## Lições do desenvolvimento

- **Chamar um método que não existe**, mesmo dentro de `pcall`, gera erro na
  tela do jogo. O mod confere se o método existe antes de chamar.
- **Acentos em textos gravados pelo Lua** saem embaralhados. Tudo que vai
  para arquivo ou para a tela usa só ASCII.
- **O "oi" do jogador** (o aviso de que entrou) é repetido até o servidor
  confirmar. Mandado cedo demais, ele se perdia.
- **Ícone e retângulo** só podem ser desenhados a partir de um elemento de
  interface. A vitrine cria um de 1x1 pixel no canto da tela, que não pega o
  mouse, e desenha a partir dele.
- **Os 77 ícones** são gerados por um script Python a partir dos emojis do
  catálogo (fonte Noto Color Emoji, licença SIL OFL 1.1): 16x16, 10 cores e
  contorno. Uma medalha nova no catálogo pede só rodar o script de novo.

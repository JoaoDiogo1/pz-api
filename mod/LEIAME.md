# Mod PZ API Ponte

Liga o servidor de Project Zomboid (B42, testado na 42.21) ao painel pz-api.

- **Repórter** (`42/media/lua/client`): roda no jogo de cada jogador e manda ao
  servidor a ficha do personagem a cada minuto e os acontecimentos (mortes,
  curativos em outro jogador, consertos, isca, carro destruído, morte).
- **Carteiro** (`42/media/lua/server`): confere o que chega, conta as mortes
  pelo próprio servidor (`morte_srv`, a contagem oficial) e grava em
  `Zomboid/Lua/pzapi_eventos.log` e `pzapi_fotos.json`.
- **Vitrine** (`42/media/lua/client/PzApiPonte/Vitrine.lua`, desde a 0.3.0):
  desenha em cima de quem está perto (20 tiles) a tag escolhida no painel e o
  perigo da vida atual entre colchetes: Perigoso (15), Letal (60), Ceifador
  (150), contando NPC 1 e jogador 3; zera ao morrer. Tudo numa plaquinha com
  borda na cor da tag e ícone em pixel art. Medalha nova: plaquinha que pula,
  brilha e solta faíscas em cima da cabeça (para quem está perto), faixa
  grande "CONQUISTA DESBLOQUEADA" na tela de quem ganhou, som de subir de
  nível e, para as raras para cima, anúncio no chat geral.

A pz-api lê os dois arquivos com `PZ_PONTE_DIR=/home/steam/Zomboid/Lua` e, a
cada 20 s, grava `pzapi_painel.txt` na mesma pasta (precisa do drop-in
`deploy/pz-api.service.d/ponte.conf`):

    V|1|<gerado em, ms>
    T|<jogador>|<tag>|<r>|<g>|<b>|<ícone>
    A|<id>|<jogador>|<texto>|<r>|<g>|<b>|<chat 0/1>|<ícone>|<rótulo>|<força 1-4>|<pontos>

Os ícones são pixel art 16x16 (gravados em 64x64) em
`42/media/textures/PzApiPonte/`, um para cada emoji do catálogo de medalhas
(nome `e-<código>`, 🎯 = `e-1f3af`). São gerados por
`docs/arte/icones_do_jogo.py` a partir da fonte Noto Color Emoji (licença SIL
OFL 1.1); o mesmo script grava a cópia da prévia do painel. Medalha nova no
catálogo: rodar o script de novo.

O carteiro lê a cada 30 s, espalha as tags e anuncia cada aviso uma vez (só com
o jogador online). Na primeira leitura depois de instalar, só aprende os avisos
que já estavam lá.

## Teste local (Windows)

1. Pasta `PzApiPonte` (esta) em `%USERPROFILE%\Zomboid\Workshop\`.
2. Hospedar com PZ API Ponte (+ A-Life, The Only Cure) e jogar.
3. Arquivos em `%USERPROFILE%\Zomboid\Lua\pzapi_*`.
4. Sem a pz-api, dá para simular o recado escrevendo `pzapi_painel.txt` à mão
   nessa pasta (uma linha `T|...` e, depois da primeira leitura, uma `A|...`).

`P.TESTE = true` (em `shared/PzApiPonte/Comum.lua`) baixa os limites da tag
para testar; publicar sempre com `false`. `P.DIAGNOSTICO` grava
`pzapi_diag_*.txt` com o que funcionou na versão do jogo.

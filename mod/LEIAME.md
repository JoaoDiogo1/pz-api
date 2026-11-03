# Mod PZ API Ponte

Liga o servidor de Project Zomboid (B42, testado na 42.21) ao painel pz-api.

- **Repórter** (`42/media/lua/client`): roda no jogo de cada jogador e manda ao
  servidor a ficha do personagem a cada minuto e os acontecimentos (mortes,
  curativos em outro jogador, consertos, isca, carro destruído, morte).
- **Carteiro** (`42/media/lua/server`): confere o que chega, conta as mortes
  pelo próprio servidor (`morte_srv`, a contagem oficial) e grava em
  `Zomboid/Lua/pzapi_eventos.log` e `pzapi_fotos.json`.
- **Tag acima do nome**: Perigoso (15), Letal (60), Ceifador (150), pelo perigo
  da vida atual (NPC 1, jogador 3); zera ao morrer.

A pz-api lê os dois arquivos com `PZ_PONTE_DIR=/home/steam/Zomboid/Lua`.

## Teste local (Windows)

1. Pasta `PzApiPonte` (esta) em `%USERPROFILE%\Zomboid\Workshop\`.
2. Hospedar com PZ API Ponte (+ A-Life, The Only Cure) e jogar.
3. Arquivos em `%USERPROFILE%\Zomboid\Lua\pzapi_*`.

`P.TESTE = true` (em `shared/PzApiPonte/Comum.lua`) baixa os limites da tag
para testar; publicar sempre com `false`. `P.DIAGNOSTICO` grava
`pzapi_diag_*.txt` com o que funcionou na versão do jogo.

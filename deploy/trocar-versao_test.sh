#!/usr/bin/env bash
# Testes do trocar-versao.sh num servidor de mentira (pastas temporárias,
# systemctl e SteamCMD falsos). Roda no notebook: bash deploy/trocar-versao_test.sh
set -uo pipefail

SCRIPT="$(cd "$(dirname "$0")" && pwd)/trocar-versao.sh"
falhas=0

ok() { echo "ok   - $1"; }
erro() { echo "FALHA - $1"; falhas=$((falhas + 1)); }

# montar: cria um servidor falso numa pasta nova e exporta as variáveis.
montar() {
	T=$(mktemp -d)
	mkdir -p "$T/pz/steamapps" "$T/home/Saves/Multiplayer/servertest" "$T/home/db" "$T/bin"
	echo "mundo antigo" >"$T/home/Saves/Multiplayer/servertest/map.bin"
	echo "jogadores" >"$T/home/db/servertest.db"
	printf '"AppState"\n{\n\t"buildid"\t\t"111"\n\t"UserConfig"\n\t{\n\t\t"BetaKey"\t\t"42.19"\n\t}\n}\n' >"$T/pz/steamapps/appmanifest_380870.acf"
	echo "2026-10-01 Backup concluido com sucesso" >"$T/backup.log"
	echo "${ESTADO_INICIAL:-active}" >"$T/estado"

	cat >"$T/bin/systemctl" <<'FAKE'
#!/usr/bin/env bash
case "$1" in
is-active) cat "$T/estado"; [ "$(cat "$T/estado")" = active ] ;;
stop) echo inactive >"$T/estado"; [ "${FAKE_BACKUP_OK:-1}" = 1 ] && echo "$(date) Backup concluido com sucesso" >>"$T/backup.log"; true ;;
esac
FAKE
	cat >"$T/bin/steamcmd.sh" <<'FAKE'
#!/usr/bin/env bash
echo "$*" >"$T/steam-args"
if [ "${FAKE_STEAM_OK:-1}" = 1 ]; then
	printf '"AppState"\n{\n\t"buildid"\t\t"222"\n}\n' >"$T/pz/steamapps/appmanifest_380870.acf"
	echo "Success! App '380870' fully installed."
else
	echo "ERROR! Failed to install app '380870' (No subscription)"
fi
FAKE
	chmod +x "$T/bin/systemctl" "$T/bin/steamcmd.sh"
	export T PZ_USUARIO="" PZ_EXIGIR_ROOT=0 PZ_DIR_INSTALACAO="$T/pz" PZ_STEAMCMD="$T/bin/steamcmd.sh" \
		PZ_HOME_JOGO="$T/home" PZ_LOG_BACKUP="$T/backup.log" PZ_LOG_TROCA="$T/troca.log" PZ_SYSTEMCTL="$T/bin/systemctl"
}

# 1. Sem --confirmar: só mostra o plano.
montar
saida=$(bash "$SCRIPT" --branch public 2>&1)
if grep -q "Nada foi alterado" <<<"$saida" && [ ! -f "$T/steam-args" ] && [ "$(cat "$T/estado")" = active ]; then
	ok "sem --confirmar não muda nada"
else erro "sem --confirmar mexeu em algo"; fi

# 2. Atualização simples: para com backup, atualiza, mantém o mundo.
montar
if bash "$SCRIPT" --branch 42.19 --confirmar >/dev/null 2>&1 &&
	[ "$(cat "$T/estado")" = inactive ] && grep -q -- "-beta 42.19 validate" "$T/steam-args" &&
	[ -f "$T/home/Saves/Multiplayer/servertest/map.bin" ]; then
	ok "atualiza na branch 42.19 e mantém o mundo"
else erro "atualização simples"; fi

# 3. Branch pública: passa "-beta public" explícito e relê a lista de branches
#    (sem isso o SteamCMD fica na BetaKey antiga do appmanifest).
montar
bash "$SCRIPT" --branch public --confirmar >/dev/null 2>&1
if [ -f "$T/steam-args" ] && grep -q -- "-beta public validate" "$T/steam-args" &&
	grep -q -- "+app_info_update 1 +app_update" "$T/steam-args"; then
	ok "branch public passa -beta public e +app_info_update 1"
else erro "branch public sem -beta public ou sem +app_info_update"; fi

# 4. Novo mundo: arquiva (renomeia) mundo e banco, nunca apaga.
montar
bash "$SCRIPT" --branch public --novo-mundo --confirmar >/dev/null 2>&1
arquivado=$(ls -d "$T"/home/Saves/Multiplayer/servertest-arquivado-*-build111 2>/dev/null | head -1)
if [ ! -e "$T/home/Saves/Multiplayer/servertest" ] && [ -f "$arquivado/map.bin" ] &&
	ls "$T"/home/db/servertest-arquivado-*-build111.db >/dev/null 2>&1; then
	ok "novo mundo arquiva mundo e banco com a build antiga no nome"
else erro "novo mundo não arquivou direito"; fi

# 5. Backup não confirmado: para e NÃO atualiza nem mexe no mundo.
montar
if FAKE_BACKUP_OK=0 bash "$SCRIPT" --branch public --novo-mundo --confirmar >/dev/null 2>&1; then
	erro "seguiu sem backup confirmado"
elif [ ! -f "$T/steam-args" ] && [ -f "$T/home/Saves/Multiplayer/servertest/map.bin" ]; then
	ok "sem backup confirmado, para antes do SteamCMD"
else erro "sem backup confirmado, mexeu em algo"; fi

# 6. SteamCMD falhou: não arquiva o mundo.
montar
if FAKE_STEAM_OK=0 bash "$SCRIPT" --branch public --novo-mundo --confirmar >/dev/null 2>&1; then
	erro "seguiu com o SteamCMD falhando"
elif [ -f "$T/home/Saves/Multiplayer/servertest/map.bin" ]; then
	ok "SteamCMD falhou: o mundo fica onde estava"
else erro "SteamCMD falhou e o mundo foi mexido"; fi

# 7. Jogo já parado e nenhum backup no log: recusa.
ESTADO_INICIAL=inactive montar
: >"$T/backup.log"
if bash "$SCRIPT" --branch public --confirmar >/dev/null 2>&1 || [ -f "$T/steam-args" ]; then
	erro "atualizou sem nenhum backup"
else ok "jogo parado sem backup no log: recusa"; fi

# 8. Nome de branch estranho: recusa antes de tudo.
montar
if bash "$SCRIPT" --branch '42.19;rm -rf /' --confirmar >/dev/null 2>&1; then
	erro "aceitou branch com caracteres perigosos"
else ok "branch com caracteres perigosos é recusada"; fi

echo
if [ "$falhas" -eq 0 ]; then echo "todos os testes passaram"; else echo "$falhas teste(s) falharam"; exit 1; fi

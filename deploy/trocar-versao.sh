#!/usr/bin/env bash
# Troca a versão (branch do Steam) do servidor de Project Zomboid com segurança.
#
#   sudo ./trocar-versao.sh --branch public                  mostra o plano (não muda nada)
#   sudo ./trocar-versao.sh --branch public --confirmar      faz de verdade
#   sudo ./trocar-versao.sh --branch public --novo-mundo --confirmar
#
# Ordem: (1) para o jogo e EXIGE a linha nova de backup no log; (2) atualiza
# pelo SteamCMD e exige o "Success!"; (3) só com --novo-mundo, arquiva o mundo
# antigo (renomeia, nunca apaga). Não liga o jogo no fim e não altera o
# zomboid.service, o pz-backup.sh nem o .ini do servidor.
set -euo pipefail

# Caminhos do servidor (podem ser trocados por variáveis de ambiente).
PZ_USUARIO="${PZ_USUARIO-steam}"
PZ_DIR_INSTALACAO="${PZ_DIR_INSTALACAO:-/home/steam/pzserver}"
PZ_STEAMCMD="${PZ_STEAMCMD:-/home/steam/steamcmd/steamcmd.sh}"
PZ_HOME_JOGO="${PZ_HOME_JOGO:-/home/steam/Zomboid}"
PZ_SERVIDOR="${PZ_SERVIDOR:-servertest}"
PZ_SERVICO="${PZ_SERVICO:-zomboid.service}"
PZ_LOG_BACKUP="${PZ_LOG_BACKUP:-/var/log/pz-backup.log}"
PZ_LOG_TROCA="${PZ_LOG_TROCA:-/var/log/pz-troca-versao.log}"
PZ_SYSTEMCTL="${PZ_SYSTEMCTL:-systemctl}"
PZ_EXIGIR_ROOT="${PZ_EXIGIR_ROOT:-1}"

APP_ID=380870
MARCADOR_BACKUP="Backup concluido com sucesso"
MANIFESTO="$PZ_DIR_INSTALACAO/steamapps/appmanifest_${APP_ID}.acf"

branch=""
novo_mundo=0
confirmar=0

uso() {
	sed -n '2,11p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
}

falhar() {
	echo "ERRO: $*" >&2
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--branch)
		[ $# -ge 2 ] || uso
		branch="$2"
		shift 2
		;;
	--novo-mundo) novo_mundo=1; shift ;;
	--confirmar) confirmar=1; shift ;;
	-h | --help) uso ;;
	*) echo "opção desconhecida: $1" >&2; uso ;;
	esac
done

[ -n "$branch" ] || uso
[[ "$branch" =~ ^[A-Za-z0-9._-]+$ ]] || falhar "nome de branch inválido: $branch"

como_jogo() { # roda um comando como o usuário dono do jogo
	if [ -n "$PZ_USUARIO" ]; then sudo -u "$PZ_USUARIO" "$@"; else "$@"; fi
}

contar_backups() {
	grep -cF "$MARCADOR_BACKUP" "$PZ_LOG_BACKUP" 2>/dev/null || true
}

ler_buildid() {
	[ -f "$MANIFESTO" ] || { echo "desconhecido"; return; }
	grep '"buildid"' "$MANIFESTO" | head -1 | awk -F'"' '{print $4}' || true
}

ler_betakey() { # branch montada hoje ("" = pública)
	[ -f "$MANIFESTO" ] || return 0
	grep '"BetaKey"' "$MANIFESTO" | tail -1 | awk -F'"' '{print $4}' || true
}

# Sempre passa -beta, inclusive "public": sem ele o SteamCMD continua na
# BetaKey gravada no appmanifest (foi assim que a 42.19 não saiu do lugar em
# 16/10). +app_info_update 1 antes faz o SteamCMD reler a lista de branches.
args_branch=(-beta "$branch")

# ---- Plano --------------------------------------------------------------------
echo "== Troca de versão do Project Zomboid =="
echo "Branch pedida:      $branch"
echo "Build instalada:    $(ler_buildid) (branch atual: $(ler_betakey || true))"
echo "Serviço do jogo:    $PZ_SERVICO ($("$PZ_SYSTEMCTL" is-active "$PZ_SERVICO" || true))"
echo "Mundo:              $PZ_HOME_JOGO/Saves/Multiplayer/$PZ_SERVIDOR"
if [ "$novo_mundo" -eq 1 ]; then
	echo "Novo mundo:         SIM (o mundo atual e o banco de jogadores serão ARQUIVADOS, não apagados)"
else
	echo "Novo mundo:         não (o mundo atual continua)"
fi
echo "Comando do SteamCMD: $PZ_STEAMCMD +force_install_dir $PZ_DIR_INSTALACAO +login anonymous +app_info_update 1 +app_update $APP_ID ${args_branch[*]} validate +quit"

if [ "$confirmar" -ne 1 ]; then
	echo
	echo "Nada foi alterado. Confira o plano e rode de novo com --confirmar."
	exit 0
fi

# ---- Execução --------------------------------------------------------------------
if [ "$PZ_EXIGIR_ROOT" = "1" ] && [ "$(id -u)" -ne 0 ]; then
	falhar "rode com sudo"
fi
[ -x "$PZ_STEAMCMD" ] || falhar "SteamCMD não encontrado em $PZ_STEAMCMD"
[ -d "$PZ_DIR_INSTALACAO" ] || falhar "pasta do servidor não encontrada: $PZ_DIR_INSTALACAO"

exec > >(tee -a "$PZ_LOG_TROCA") 2>&1
echo
echo "== $(date '+%F %T') início (branch $branch) =="

# 1. Parar o jogo e exigir o backup novo (a mesma regra do painel).
if [ "$("$PZ_SYSTEMCTL" is-active "$PZ_SERVICO" || true)" = "active" ]; then
	antes=$(contar_backups)
	echo "[1/4] parando o jogo (o backup roda na parada)..."
	"$PZ_SYSTEMCTL" stop "$PZ_SERVICO"
	depois=$(contar_backups)
	if [ "$depois" -le "$antes" ]; then
		falhar "backup NÃO confirmado no log ($antes -> $depois linhas). Nada foi atualizado; investigue o $PZ_LOG_BACKUP."
	fi
	echo "[1/4] backup confirmado ($antes -> $depois linhas de sucesso)"
else
	ultimo=$(grep -F "$MARCADOR_BACKUP" "$PZ_LOG_BACKUP" 2>/dev/null | tail -1 || true)
	[ -n "$ultimo" ] || falhar "o jogo já está parado e não há nenhum backup bem-sucedido no log. Ligue e desligue pelo painel antes."
	echo "[1/4] o jogo já estava parado; último backup: $ultimo"
fi

# 2. Atualizar pelo SteamCMD (como o usuário dono do jogo).
build_antes=$(ler_buildid)
echo "[2/4] atualizando pelo SteamCMD (pode levar vários minutos)..."
saida=$(como_jogo "$PZ_STEAMCMD" +force_install_dir "$PZ_DIR_INSTALACAO" +login anonymous \
	+app_info_update 1 +app_update "$APP_ID" "${args_branch[@]}" validate +quit 2>&1) || true
echo "$saida" | tail -5
if ! grep -qF "Success! App '$APP_ID' fully installed." <<<"$saida"; then
	falhar "o SteamCMD não confirmou a instalação. O mundo não foi mexido; o jogo continua parado."
fi
build_depois=$(ler_buildid)
betakey=$(ler_betakey || true)
echo "[2/4] build $build_antes -> $build_depois (branch montada: ${betakey:-pública})"
if [ "$branch" = "public" ] && [ -n "$betakey" ]; then
	echo "AVISO: o Steam ainda indica a branch '$betakey'. Pode ser preciso repetir com --branch public após conferir."
fi

# 3. Arquivar o mundo antigo (só com --novo-mundo). Renomeia, nunca apaga.
if [ "$novo_mundo" -eq 1 ]; then
	sufixo="arquivado-$(date +%Y%m%d-%H%M%S)-build${build_antes}"
	mundo="$PZ_HOME_JOGO/Saves/Multiplayer/$PZ_SERVIDOR"
	banco="$PZ_HOME_JOGO/db/$PZ_SERVIDOR.db"
	if [ -d "$mundo" ]; then
		mv "$mundo" "$mundo-$sufixo"
		echo "[3/4] mundo arquivado em $mundo-$sufixo"
	else
		echo "[3/4] não havia mundo em $mundo"
	fi
	if [ -f "$banco" ]; then
		mv "$banco" "${banco%.db}-$sufixo.db"
		echo "[3/4] banco de jogadores arquivado em ${banco%.db}-$sufixo.db"
	fi
else
	echo "[3/4] mundo mantido"
fi

# 4. Fim: o jogo fica parado de propósito.
echo "[4/4] pronto. O jogo continua PARADO: ligue pelo painel e confira o SERVER STARTED."
echo "      Lembrete: os jogadores precisam estar na mesma branch no Steam ($branch)."
echo "== $(date '+%F %T') fim =="

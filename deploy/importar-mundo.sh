#!/usr/bin/env bash
# Instala o mundo de outro servidor (save + configuração) no lugar do mundo atual.
#
#   sudo ./importar-mundo.sh --pasta /tmp/importar               mostra o plano (não muda nada)
#   sudo ./importar-mundo.sh --pasta /tmp/importar --confirmar   faz de verdade
#
# A pasta precisa ter: servertest.zip (o mundo, com a pasta servertest/ dentro),
# servertest.ini, servertest_SandboxVars.lua, servertest_spawnregions.lua e,
# opcional, servertest_spawnpoints.lua (todos do servidor de origem).
#
# Regras: o jogo precisa estar PARADO e o mundo atual já ARQUIVADO (rode antes o
# trocar-versao.sh --novo-mundo). Do .ini de origem vêm SÓ Mods, WorkshopItems e
# Map; portas, senhas, RCON e o resto continuam os nossos. Os arquivos de
# configuração atuais ganham uma cópia .bak antes de qualquer troca.
set -euo pipefail

PZ_USUARIO="${PZ_USUARIO-steam}"
PZ_HOME_JOGO="${PZ_HOME_JOGO:-/home/steam/Zomboid}"
PZ_SERVIDOR="${PZ_SERVIDOR:-servertest}"
PZ_SERVICO="${PZ_SERVICO:-zomboid.service}"
PZ_SYSTEMCTL="${PZ_SYSTEMCTL:-systemctl}"
PZ_EXIGIR_ROOT="${PZ_EXIGIR_ROOT:-1}"

pasta=""
confirmar=0

uso() {
	sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
}

falhar() {
	echo "ERRO: $*" >&2
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--pasta)
		[ $# -ge 2 ] || uso
		pasta="$2"
		shift 2
		;;
	--confirmar) confirmar=1; shift ;;
	-h | --help) uso ;;
	*) echo "opção desconhecida: $1" >&2; uso ;;
	esac
done
[ -n "$pasta" ] || uso

como_jogo() {
	if [ -n "$PZ_USUARIO" ]; then sudo -u "$PZ_USUARIO" "$@"; else "$@"; fi
}

s="$PZ_SERVIDOR"
zip="$pasta/$s.zip"
ini_origem="$pasta/$s.ini"
dir_server="$PZ_HOME_JOGO/Server"
mundo="$PZ_HOME_JOGO/Saves/Multiplayer/$s"
ini="$dir_server/$s.ini"

# ---- Conferências (valem também para o plano) ---------------------------------
for f in "$zip" "$ini_origem" "$pasta/${s}_SandboxVars.lua" "$pasta/${s}_spawnregions.lua"; do
	[ -f "$f" ] || falhar "arquivo não encontrado: $f"
done
[ -f "$ini" ] || falhar "o .ini atual não existe: $ini"
command -v python3 >/dev/null || falhar "python3 não encontrado"

# O ZIP só pode ter a pasta do mundo, sem caminhos que escapem dela.
python3 -I - "$zip" "$s" <<'PY' || falhar "o ZIP do mundo não passou na conferência"
import sys, zipfile
caminho, nome = sys.argv[1], sys.argv[2]
z = zipfile.ZipFile(caminho)
nomes = z.namelist()
ruins = [n for n in nomes if n.startswith('/') or '..' in n.split('/') or not n.startswith(nome + '/')]
if ruins:
    print("caminhos fora de %s/: %s" % (nome, ruins[:5]))
    sys.exit(1)
for essencial in ('map_t.bin', 'players.db'):
    if nome + '/' + essencial not in nomes:
        print("falta %s/%s no ZIP" % (nome, essencial))
        sys.exit(1)
total = sum(i.file_size for i in z.infolist())
print("ZIP ok: %d arquivos, %.0f MB descompactado" % (len(nomes), total / 1e6))
PY

linha() { grep -m1 "^$1=" "$ini_origem" | cut -d= -f2- | tr -d '\r' || true; }
mods_origem=$(linha Mods)
workshop_origem=$(linha WorkshopItems)
map_origem=$(linha Map)
[ -n "$workshop_origem" ] || falhar "o .ini de origem não tem WorkshopItems="
[ -n "$map_origem" ] || falhar "o .ini de origem não tem Map="

# Mods sem repetição, na mesma ordem.
mods_limpos=$(printf '%s' "$mods_origem" | tr ';' '\n' | awk 'NF && !visto[$0]++' | paste -sd';' -)

echo "== Importar mundo ($s) =="
echo "Serviço do jogo:  $PZ_SERVICO ($("$PZ_SYSTEMCTL" is-active "$PZ_SERVICO" || true))"
echo "Mundo de destino: $mundo $( [ -e "$mundo" ] && echo '(EXISTE: arquive antes)' || echo '(livre)')"
echo "Mods:             $(printf '%s' "$mods_limpos" | tr ';' '\n' | grep -c .) (sem repetidos)"
echo "WorkshopItems:    $(printf '%s' "$workshop_origem" | tr ';' '\n' | grep -c .)"
echo "Map:              $map_origem"
echo "Arquivos trocados (com .bak): $s.ini (só Mods/WorkshopItems/Map), ${s}_SandboxVars.lua, ${s}_spawnregions.lua$( [ -f "$pasta/${s}_spawnpoints.lua" ] && echo ", ${s}_spawnpoints.lua")"

if [ "$confirmar" -ne 1 ]; then
	echo
	echo "Nada foi alterado. Confira o plano e rode de novo com --confirmar."
	exit 0
fi

# ---- Execução -------------------------------------------------------------------
if [ "$PZ_EXIGIR_ROOT" = "1" ] && [ "$(id -u)" -ne 0 ]; then
	falhar "rode com sudo"
fi
[ "$("$PZ_SYSTEMCTL" is-active "$PZ_SERVICO" || true)" != "active" ] || falhar "o jogo está LIGADO. Pare pelo painel (ou pelo trocar-versao.sh) antes."
[ ! -e "$mundo" ] || falhar "já existe um mundo em $mundo. Rode o trocar-versao.sh --novo-mundo para arquivá-lo."

marca="bak-$(date +%Y%m%d-%H%M%S)-antes-importar"

echo "[1/4] extraindo o mundo..."
como_jogo mkdir -p "$PZ_HOME_JOGO/Saves/Multiplayer"
como_jogo python3 -I -c 'import sys, zipfile; zipfile.ZipFile(sys.argv[1]).extractall(sys.argv[2])' "$zip" "$PZ_HOME_JOGO/Saves/Multiplayer"
echo "[1/4] mundo em $mundo ($(du -sh "$mundo" | cut -f1))"

echo "[2/4] guardando a configuração atual (.$marca)..."
for f in "$s.ini" "${s}_SandboxVars.lua" "${s}_spawnregions.lua" "${s}_spawnpoints.lua"; do
	[ -f "$dir_server/$f" ] && como_jogo cp -p "$dir_server/$f" "$dir_server/$f.$marca"
done

echo "[3/4] instalando regras e locais de nascimento..."
for f in "${s}_SandboxVars.lua" "${s}_spawnregions.lua" "${s}_spawnpoints.lua"; do
	[ -f "$pasta/$f" ] || continue
	como_jogo cp "$pasta/$f" "$dir_server/$f"
done

echo "[4/4] trocando Mods, WorkshopItems e Map no $s.ini..."
como_jogo python3 -I - "$ini" "$mods_limpos" "$workshop_origem" "$map_origem" <<'PY'
import sys
caminho, mods, workshop, mapa = sys.argv[1:5]
novos = {'Mods': mods, 'WorkshopItems': workshop, 'Map': mapa}
linhas = open(caminho, encoding='utf-8').read().split('\n')
vistos = set()
for i, l in enumerate(linhas):
    chave = l.split('=', 1)[0]
    if chave in novos and '=' in l and chave not in vistos:
        linhas[i] = chave + '=' + novos[chave]
        vistos.add(chave)
for chave in novos:
    if chave not in vistos:
        linhas.append(chave + '=' + novos[chave])
open(caminho, 'w', encoding='utf-8').write('\n'.join(linhas))
print("ini atualizado:", ', '.join(sorted(novos)))
PY

echo "Pronto. O jogo continua PARADO: ligue e acompanhe o download dos mods e o SERVER STARTED."
echo "Para desfazer: pare o jogo, apague $mundo e restaure os arquivos *.$marca em $dir_server."

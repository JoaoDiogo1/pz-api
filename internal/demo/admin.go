package demo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Diagnostico responde os comandos do painel de diagnóstico com saídas de
// exemplo (modo demonstração). Nada roda de verdade.
type Diagnostico struct{}

func (Diagnostico) Executar(ctx context.Context, comando string) (string, error) {
	switch {
	case strings.Contains(comando, "systemctl status"):
		return "● zomboid.service - Project Zomboid Dedicated Server\n     Loaded: loaded (/etc/systemd/system/zomboid.service; enabled)\n     Active: active (running) since Fri 2026-10-16 19:02:11 UTC; 1h 12min ago\n   Main PID: 1234 (ProjectZomboid6)\n", nil
	case strings.Contains(comando, "pz-api.service"):
		return "presença de jogadores de demonstração ativada\ncabeçalho secreto do CloudFront ligado\npz-api ouvindo em [::]:8080\n", nil
	case strings.Contains(comando, "ActiveEnterTimestamp"):
		return "serviço ativo desde: Fri 2026-10-16 19:02:11 UTC\nSERVER STARTED: 1\nLuaNet [DONE]:  1\n", nil
	case strings.Contains(comando, "journalctl -u zomboid"):
		return "2026-10-16T19:05:40+0000 LOG  : Network  > *** SERVER STARTED ****\n2026-10-16T19:06:31+0000 LOG  : General  > RCON: listening on port 27015\n", nil
	case strings.Contains(comando, "pz-backup.log"):
		return "2026-10-15 22:10:03 Enviando para o S3...\n2026-10-15 22:10:24 === Backup concluido com sucesso ===\n\nbackups com sucesso no log: 61\n", nil
	case strings.Contains(comando, "ss -ltnup"):
		return "Netid State  Local Address:Port  Process\ntcp   LISTEN *:8080              users:((\"pz-api\"))\ntcp   LISTEN 127.0.0.1:27015     users:((\"ProjectZomboid6\"))\nudp   UNCONN 0.0.0.0:16261       users:((\"ProjectZomboid6\"))\nudp   UNCONN 0.0.0.0:16262       users:((\"ProjectZomboid6\"))\n", nil
	case strings.Contains(comando, "ufw status"):
		return "Status: active\n\n     To              Action      From\n[ 1] 16261/udp       ALLOW IN    Anywhere\n[ 2] 16262/udp       ALLOW IN    Anywhere\n[ 3] 8080/tcp        ALLOW IN    Anywhere   # pz-api via CloudFront\n", nil
	case strings.Contains(comando, "df -h"):
		return "Filesystem  Size  Used Avail Use% Mounted on\n/dev/root    30G   17G   13G  57% /\n\n               total   used   free\nMem:            15Gi   11Gi  0.8Gi\nSwap:          4.0Gi  0.1Gi  3.9Gi\n", nil
	}
	return "", fmt.Errorf("modo demonstração: sem saída de exemplo para %q", comando)
}

// linhasConsole são o "jogo" escrevendo no console, em loop.
var linhasConsole = []string{
	"LOG  : General  > Saving map...",
	"LOG  : General  > Saved map in 812 ms",
	"LOG  : Network  > Connected new client Corvo Negro ID # 3",
	"LOG  : General  > [Zombie] population 4120 in cell 33x21",
	"LOG  : Network  > Disconnected player \"Ana\"",
	"LOG  : Lua      > ATA2Tuning|pzkTrailerRegularContainer added successfully.",
}

// NewLogConsole cria um server-console.txt de mentira numa pasta temporária
// e escreve uma linha nova a cada intervalo, até o ctx acabar. Devolve o
// caminho do arquivo.
func NewLogConsole(ctx context.Context, intervalo time.Duration) (string, error) {
	pasta, err := os.MkdirTemp("", "pz-demo-console")
	if err != nil {
		return "", err
	}
	caminho := filepath.Join(pasta, "server-console.txt")
	inicio := "LOG  : Network  > *** SERVER STARTED ****\nLOG  : General  > RCON: listening on port 27015\n"
	if err := os.WriteFile(caminho, []byte(inicio), 0o644); err != nil {
		return "", err
	}
	go func() {
		defer os.RemoveAll(pasta)
		f, err := os.OpenFile(caminho, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return
		}
		defer f.Close()
		for i := 0; ; i++ {
			select {
			case <-ctx.Done():
				return
			case <-time.After(intervalo):
			}
			fmt.Fprintf(f, "%s %s\n", time.Now().Format("[02-01-06 15:04:05.000]"), linhasConsole[i%len(linhasConsole)])
		}
	}()
	return caminho, nil
}

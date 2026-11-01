package demo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// NewPastaPerkLog grava um PerkLog de exemplo (formato do B42, Steam IDs de
// mentira) numa pasta temporária, com datas relativas a agora, e devolve a pasta.
func NewPastaPerkLog(agora time.Time) (string, error) {
	pasta, err := os.MkdirTemp("", "pz-demo-perklog")
	if err != nil {
		return "", err
	}
	quando := func(horasAtras int) string {
		return agora.UTC().Add(-time.Duration(horasAtras)*time.Hour).Format("02-01-06 15:04:05") + ".000"
	}
	habilidades := func(madeira, medico, furtivo int) string {
		return fmt.Sprintf("Cooking=1, Fitness=5, Strength=5, Woodwork=%d, Doctor=%d, Sneak=%d, Aiming=0, Mechanics=0", madeira, medico, furtivo)
	}
	// Posições: Rosewood (8150,11650), Muldraugh (10800,9800), Louisville (13000,2500).
	linhas := []string{
		fmt.Sprintf("[%s] [1][Ana][8150,11650,0][Login][Hours Survived: 30].", quando(80)),
		fmt.Sprintf("[%s] [1][Ana][8150,11650,0][%s][Hours Survived: 30].", quando(80), habilidades(4, 1, 2)),
		fmt.Sprintf("[%s] [2][Corvo Negro][10800,9800,0][Login][Hours Survived: 12].", quando(70)),
		fmt.Sprintf("[%s] [2][Corvo Negro][10800,9800,0][%s][Hours Survived: 12].", quando(70), habilidades(2, 3, 1)),
		fmt.Sprintf("[%s] [3][Pedro][8150,11650,0][Login][Hours Survived: 40].", quando(60)),
		fmt.Sprintf("[%s] [3][Pedro][10800,9800,0][Died][Hours Survived: 41].", quando(59)),
		fmt.Sprintf("[%s] [1][Ana][10800,9800,0][Woodwork][5][Hours Survived: 52].", quando(20)),
		fmt.Sprintf("[%s] [1][Ana][13000,2500,0][Woodwork][6][Hours Survived: 60].", quando(12)),
	}
	caminho := filepath.Join(pasta, "logs_demo", "demo_PerkLog.txt")
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(caminho, []byte(strings.Join(linhas, "\n")+"\n"), 0o644); err != nil {
		return "", err
	}
	// Entradas e saídas (medalhas de tempo online): Ana numa maratona de 5h
	// com o grupo todo junto por 1h, e ainda online agora.
	sessao := func(nome string, entrou, saiu int) []string {
		l := []string{fmt.Sprintf("[%s] 7656 %q fully connected (1,1,0).", quando(entrou), nome)}
		if saiu >= 0 {
			l = append(l, fmt.Sprintf("[%s] 7656 %q disconnected player (1,1,0).", quando(saiu), nome))
		}
		return l
	}
	var usuarios []string
	usuarios = append(usuarios, sessao("Ana", 30, 25)...)
	usuarios = append(usuarios, sessao("Corvo Negro", 28, 26)...)
	usuarios = append(usuarios, sessao("Pedro", 28, 27)...)
	usuarios = append(usuarios, sessao("Bia", 28, 26)...)
	usuarios = append(usuarios, sessao("Ana", 2, -1)...)
	return pasta, os.WriteFile(filepath.Join(pasta, "logs_demo", "demo_user.txt"), []byte(strings.Join(usuarios, "\n")+"\n"), 0o644)
}

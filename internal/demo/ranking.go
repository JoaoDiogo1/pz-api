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
	linhas := []string{
		fmt.Sprintf("[%s] [1][Ana][9931,11198,0][Login][Hours Survived: 30].", quando(80)),
		fmt.Sprintf("[%s] [1][Ana][9931,11198,0][%s][Hours Survived: 30].", quando(80), habilidades(4, 1, 2)),
		fmt.Sprintf("[%s] [2][Corvo Negro][7792,11201,0][Login][Hours Survived: 12].", quando(70)),
		fmt.Sprintf("[%s] [2][Corvo Negro][7792,11201,0][%s][Hours Survived: 12].", quando(70), habilidades(2, 3, 1)),
		fmt.Sprintf("[%s] [3][Pedro][2599,10895,0][Login][Hours Survived: 40].", quando(60)),
		fmt.Sprintf("[%s] [3][Pedro][2599,10895,0][Died][Hours Survived: 41].", quando(59)),
		fmt.Sprintf("[%s] [1][Ana][9931,11198,0][Woodwork][5][Hours Survived: 52].", quando(20)),
	}
	caminho := filepath.Join(pasta, "logs_demo", "demo_PerkLog.txt")
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return "", err
	}
	return pasta, os.WriteFile(caminho, []byte(strings.Join(linhas, "\n")+"\n"), 0o644)
}

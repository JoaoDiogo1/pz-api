// Package ranking monta o ranking do painel a partir do PerkLog, o registro
// que o próprio jogo grava a cada login, morte e subida de nível:
//
//	[17-10-26 15:56:43.641] [7656...][Corvo][7792,11201,0][Login][Hours Survived: 2].
//	[17-10-26 15:56:43.641] [7656...][Corvo][7792,11201,0][Cooking=0, Fitness=5, ...][Hours Survived: 2].
//	[11-07-26 19:11:23.065] [7656...][joao mela cueca][8323,11635,0][Died][Hours Survived: 12].
//
// Só leitura: nada aqui escreve no jogo. A Steam ID é lida só para validar a
// linha e não sai na resposta. A posição (x, y) vira o nome da cidade (mapa.go).
package ranking

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Tipo do que aconteceu na linha.
type Tipo int

const (
	Outro       Tipo = iota
	Entrou           // [Login]
	Morreu           // [Died]
	Habilidades      // [Cooking=0, Fitness=5, ...]: foto de todas as habilidades
	SubiuNivel       // [Carpentry][3]: uma habilidade só
)

// Linha é uma linha do PerkLog já entendida.
type Linha struct {
	Quando      time.Time
	Jogador     string
	Tipo        Tipo
	Horas       int            // "Hours Survived" da vida atual
	Habilidades map[string]int // Habilidades (todas) ou SubiuNivel (uma)
	X, Y        int            // posição do personagem no mapa
}

// O meio da linha fica solto ([^\n]*) porque a subida de nível tem dois
// colchetes ("[Carpentry][3]") e a foto de habilidades tem vírgulas.
var linhaPerk = regexp.MustCompile(`^\[(\d\d-\d\d-\d\d \d\d:\d\d:\d\d)(?:\.\d+)?\]\s*\[[^\]]*\]\[([^\]]+)\]\[(-?\d+),(-?\d+),-?\d+\]\[(.*)\]\[Hours Survived: (\d+)\]\.?\s*$`)

var subiuNivel = regexp.MustCompile(`^([A-Za-z]+)\]\[(\d+)$`)

const formatoData = "02-01-06 15:04:05"

// LerPerkLog lê as linhas a partir de desde (inclusive). As datas do arquivo
// não têm fuso: estão no horário da máquina do jogo (fuso).
func LerPerkLog(r io.Reader, fuso *time.Location, desde time.Time) ([]Linha, error) {
	var linhas []Linha
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		l, ok := entender(s.Text(), fuso)
		if !ok || l.Quando.Before(desde) {
			continue
		}
		linhas = append(linhas, l)
	}
	return linhas, s.Err()
}

func entender(texto string, fuso *time.Location) (Linha, bool) {
	m := linhaPerk.FindStringSubmatch(strings.TrimSpace(texto))
	if m == nil {
		return Linha{}, false
	}
	quando, err := time.ParseInLocation(formatoData, m[1], fuso)
	if err != nil {
		return Linha{}, false
	}
	horas, _ := strconv.Atoi(m[6])
	x, _ := strconv.Atoi(m[3])
	y, _ := strconv.Atoi(m[4])
	l := Linha{Quando: quando, Jogador: strings.TrimSpace(m[2]), Horas: horas, X: x, Y: y}

	meio := m[5]
	switch {
	case meio == "Login":
		l.Tipo = Entrou
	case meio == "Died":
		l.Tipo = Morreu
	case subiuNivel.MatchString(meio):
		sm := subiuNivel.FindStringSubmatch(meio)
		n, _ := strconv.Atoi(sm[2])
		l.Tipo, l.Habilidades = SubiuNivel, map[string]int{sm[1]: n}
	case strings.Contains(meio, "="):
		l.Tipo, l.Habilidades = Habilidades, map[string]int{}
		for _, par := range strings.Split(meio, ",") {
			nome, valor, ok := strings.Cut(strings.TrimSpace(par), "=")
			if n, err := strconv.Atoi(strings.TrimSpace(valor)); ok && err == nil && nome != "" {
				l.Habilidades[strings.TrimSpace(nome)] = n
			}
		}
		if len(l.Habilidades) == 0 {
			l.Tipo, l.Habilidades = Outro, nil
		}
	}
	return l, true
}

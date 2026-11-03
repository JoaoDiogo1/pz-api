package ranking

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Acontecimento é uma linha da linha do tempo do servidor.
type Acontecimento struct {
	Quando  time.Time `json:"quando"`
	Icone   string    `json:"icone"`
	Texto   string    `json:"texto"`
	Jogador string    `json:"jogador,omitempty"` // para o painel pintar o nome
}

// Recorde é um recorde da temporada ("Maior vida: Ana, 168h").
type Recorde struct {
	Icone     string   `json:"icone"`
	Titulo    string   `json:"titulo"`
	Jogadores []string `json:"jogadores"`
	Valor     string   `json:"valor"`
}

// vidasRecentes devolve as vidas do jogador, a atual primeiro (até 10).
func vidasRecentes(j *Jogador) []Vida {
	todas := append([]Vida{}, j.todasVidas...)
	if j.vidaAtual != nil {
		v := *j.vidaAtual
		v.Viva = j.Vivo
		todas = append(todas, v)
	}
	saida := []Vida{}
	for i := len(todas) - 1; i >= 0 && len(saida) < maxVidasNaFicha; i-- {
		saida = append(saida, todas[i])
	}
	return saida
}

// ultimosAcontecimentos: os mais recentes primeiro, até 25.
func ultimosAcontecimentos(lista []Acontecimento) []Acontecimento {
	sort.SliceStable(lista, func(a, b int) bool { return lista[a].Quando.After(lista[b].Quando) })
	if len(lista) > maxAcontecimentos {
		lista = lista[:maxAcontecimentos]
	}
	if lista == nil {
		lista = []Acontecimento{}
	}
	return lista
}

// recordes: os maiores valores da temporada; empates entram juntos.
func abateRecorde(f func(a *Abates) int) func(j *Jogador) float64 {
	return func(j *Jogador) float64 {
		if j.Abates == nil {
			return 0
		}
		return float64(f(j.Abates))
	}
}

func recordes(jogadores []*Jogador) []Recorde {
	type medida struct {
		icone, titulo string
		valor         func(j *Jogador) float64
		texto         func(v float64) string
	}
	horas := func(v float64) string { return strings.Replace(fmt.Sprintf("%gh", v), ".", ",", 1) }
	contagem := func(um, varios string) func(v float64) string {
		return func(v float64) string {
			if v == 1 {
				return "1 " + um
			}
			return fmt.Sprintf("%g %s", v, varios)
		}
	}
	medidas := []medida{
		{"⏳", "Maior vida", func(j *Jogador) float64 { return float64(j.MaiorVida) }, horas},
		{"🎮", "Mais tempo online", func(j *Jogador) float64 { return j.HorasOnline }, horas},
		{"🏃", "Maior maratona", func(j *Jogador) float64 { return float64(j.MaiorSessaoMin/6) / 10 }, horas},
		{"📈", "Mais níveis num dia", func(j *Jogador) float64 {
			maior := 0
			for _, n := range j.niveisPorDia {
				if n > maior {
					maior = n
				}
			}
			return float64(maior)
		}, contagem("nível", "níveis")},
		{"🗺️", "Mais cidades visitadas", func(j *Jogador) float64 { return float64(len(j.Cidades)) }, contagem("cidade", "cidades")},
		{"🔥", "Mais dias seguidos", func(j *Jogador) float64 { return float64(j.DiasSeguidos) }, contagem("dia", "dias")},
		{"🧟", "Mais zumbis mortos", abateRecorde(func(a *Abates) int { return a.Zumbis }), contagem("zumbi", "zumbis")},
		{"😈", "Mais corredores mortos", abateRecorde(func(a *Abates) int { return a.Corredores }), contagem("corredor", "corredores")},
		{"🎯", "Mais NPCs mortos", abateRecorde(func(a *Abates) int { return a.NPCs }), contagem("NPC", "NPCs")},
	}
	saida := []Recorde{}
	for _, m := range medidas {
		melhor, nomes := 0.0, []string{}
		for _, j := range jogadores {
			v := m.valor(j)
			switch {
			case v <= 0:
			case v > melhor:
				melhor, nomes = v, []string{j.Nome}
			case v == melhor:
				nomes = append(nomes, j.Nome)
			}
		}
		if melhor > 0 {
			sort.Strings(nomes)
			saida = append(saida, Recorde{Icone: m.icone, Titulo: m.titulo, Jogadores: nomes, Valor: m.texto(melhor)})
		}
	}
	return saida
}

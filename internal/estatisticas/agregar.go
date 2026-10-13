package estatisticas

import (
	"sort"
	"time"
)

// ResumoJogador junta as sessões de um jogador.
type ResumoJogador struct {
	Jogador        string    `json:"jogador"`
	Sessoes        int       `json:"sessoes"`
	MinutosJogados int       `json:"minutos_jogados"`
	UltimaEntrada  time.Time `json:"ultima_entrada"`
	Online         bool      `json:"online"`

	tempo time.Duration
}

// Estatisticas é o resultado de Agregar.
type Estatisticas struct {
	Jogadores      []ResumoJogador `json:"jogadores"`
	TotalSessoes   int             `json:"total_sessoes"`
	PicoSimultaneo int             `json:"pico_simultaneo"`
	CalculadoAte   time.Time       `json:"calculado_ate"`
}

// Agregar transforma eventos de entrada e saída em estatísticas.
//
// Regras:
//   - os eventos são ordenados por momento; no mesmo instante, a saída vem antes
//     da entrada (assim uma troca de jogadores não infla o pico);
//   - saída sem entrada anterior é ignorada (o log pode começar no meio de uma sessão);
//   - entrada repetida sem saída no meio continua a mesma sessão;
//   - sessão ainda aberta conta até ate e deixa o jogador como Online.
//     Quem chama decide o ate (por exemplo, agora, se o servidor estiver ligado).
func Agregar(eventos []Evento, ate time.Time) Estatisticas {
	ordenados := make([]Evento, len(eventos))
	copy(ordenados, eventos)
	sort.SliceStable(ordenados, func(i, j int) bool {
		a, b := ordenados[i], ordenados[j]
		if !a.Momento.Equal(b.Momento) {
			return a.Momento.Before(b.Momento)
		}
		return a.Tipo == Saida && b.Tipo == Entrada
	})

	resumos := map[string]*ResumoJogador{}
	abertas := map[string]time.Time{}
	pico := 0
	total := 0

	for _, ev := range ordenados {
		switch ev.Tipo {
		case Entrada:
			if _, jaAberta := abertas[ev.Jogador]; jaAberta {
				continue
			}
			abertas[ev.Jogador] = ev.Momento
			r := resumoDe(resumos, ev.Jogador)
			r.Sessoes++
			r.UltimaEntrada = ev.Momento
			total++
			if len(abertas) > pico {
				pico = len(abertas)
			}
		case Saida:
			inicio, aberta := abertas[ev.Jogador]
			if !aberta {
				continue
			}
			delete(abertas, ev.Jogador)
			resumoDe(resumos, ev.Jogador).tempo += ev.Momento.Sub(inicio)
		}
	}

	for jogador, inicio := range abertas {
		r := resumos[jogador]
		r.Online = true
		if ate.After(inicio) {
			r.tempo += ate.Sub(inicio)
		}
	}

	lista := make([]ResumoJogador, 0, len(resumos))
	for _, r := range resumos {
		r.MinutosJogados = int(r.tempo / time.Minute)
		lista = append(lista, *r)
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].tempo != lista[j].tempo {
			return lista[i].tempo > lista[j].tempo
		}
		return lista[i].Jogador < lista[j].Jogador
	})

	return Estatisticas{
		Jogadores:      lista,
		TotalSessoes:   total,
		PicoSimultaneo: pico,
		CalculadoAte:   ate,
	}
}

func resumoDe(resumos map[string]*ResumoJogador, jogador string) *ResumoJogador {
	r, ok := resumos[jogador]
	if !ok {
		r = &ResumoJogador{Jogador: jogador}
		resumos[jogador] = r
	}
	return r
}

package ranking

import (
	"sort"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
)

// fusoJogadores é o horário de quem joga (Brasília, sem horário de verão
// desde 2019). Decide o "dia" das sequências, a madrugada da medalha Coruja e
// a virada da semana dos desafios.
var fusoJogadores = time.FixedZone("BRT", -3*60*60)

// maxSessaoAberta: uma sessão sem saída registrada conta no máximo isto. O
// log não anota a saída de quem estava dentro quando o servidor desligou.
const maxSessaoAberta = 12 * time.Hour

// Sessao é um período online de um jogador, montado do log de usuários
// (*_user.txt: "fully connected" e "disconnected player").
type Sessao struct {
	Jogador string
	Inicio  time.Time
	Fim     time.Time
}

// SessoesDoLog transforma as entradas e saídas de UMA execução do servidor
// (um arquivo *_user.txt) em sessões. Quem ficou sem saída registrada fecha
// em fimAberto (para o arquivo atual, agora; para os antigos, o último
// registro do próprio arquivo), nunca passando de maxSessaoAberta.
//
// As regras são as mesmas das estatísticas: no mesmo instante a saída vem
// antes da entrada, saída sem entrada é ignorada e entrada repetida continua
// a mesma sessão.
func SessoesDoLog(eventos []estatisticas.Evento, fimAberto time.Time) []Sessao {
	ordenados := make([]estatisticas.Evento, len(eventos))
	copy(ordenados, eventos)
	sort.SliceStable(ordenados, func(i, j int) bool {
		a, b := ordenados[i], ordenados[j]
		if !a.Momento.Equal(b.Momento) {
			return a.Momento.Before(b.Momento)
		}
		return a.Tipo == estatisticas.Saida && b.Tipo == estatisticas.Entrada
	})
	abertas := map[string]time.Time{}
	var lista []Sessao
	for _, ev := range ordenados {
		switch ev.Tipo {
		case estatisticas.Entrada:
			if _, ja := abertas[ev.Jogador]; !ja {
				abertas[ev.Jogador] = ev.Momento
			}
		case estatisticas.Saida:
			if inicio, ok := abertas[ev.Jogador]; ok {
				delete(abertas, ev.Jogador)
				lista = append(lista, Sessao{Jogador: ev.Jogador, Inicio: inicio, Fim: ev.Momento})
			}
		}
	}
	for jogador, inicio := range abertas {
		fim := fimAberto
		if fim.Sub(inicio) > maxSessaoAberta {
			fim = inicio.Add(maxSessaoAberta)
		}
		if fim.After(inicio) {
			lista = append(lista, Sessao{Jogador: jogador, Inicio: inicio, Fim: fim})
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Inicio.Before(lista[j].Inicio) })
	return lista
}

// cortar devolve uma cópia só com o pedaço das sessões entre desde e ate.
func cortar(sessoes []Sessao, desde, ate time.Time) []Sessao {
	var saida []Sessao
	for _, s := range sessoes {
		if !desde.IsZero() && s.Inicio.Before(desde) {
			s.Inicio = desde
		}
		if s.Fim.After(ate) {
			s.Fim = ate
		}
		if s.Fim.After(s.Inicio) {
			saida = append(saida, s)
		}
	}
	return saida
}

// presenca é o que as sessões dizem de cada jogador.
type presenca struct {
	online       time.Duration
	maiorSessao  time.Duration
	diasSeguidos int
	coruja       bool          // jogou entre 0h e 4h59
	esquadrao    time.Duration // tempo com 4 ou mais pessoas online (ele + 3)
	sozinho      time.Duration // tempo como o único online
}

const (
	pessoasNoEsquadrao = 4
	horaFimMadrugada   = 5
)

func calcularPresencas(sessoes []Sessao) map[string]*presenca {
	por := map[string]*presenca{}
	dias := map[string]map[string]bool{}
	pegar := func(nome string) *presenca {
		p := por[nome]
		if p == nil {
			p = &presenca{}
			por[nome] = p
			dias[nome] = map[string]bool{}
		}
		return p
	}
	for _, s := range sessoes {
		p := pegar(s.Jogador)
		d := s.Fim.Sub(s.Inicio)
		p.online += d
		if d > p.maiorSessao {
			p.maiorSessao = d
		}
		// Cada dia (no horário de Brasília) que a sessão toca, e se passou
		// pela madrugada.
		for t := s.Inicio.In(fusoJogadores); t.Before(s.Fim); {
			dias[s.Jogador][t.Format(time.DateOnly)] = true
			if t.Hour() < horaFimMadrugada {
				p.coruja = true
			}
			proxima := time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, fusoJogadores)
			t = proxima
		}
	}
	for nome, ds := range dias {
		por[nome].diasSeguidos = maiorSequencia(ds)
	}
	companhia(sessoes, por)
	return por
}

// companhia varre a linha do tempo contando quantos estavam online juntos.
func companhia(sessoes []Sessao, por map[string]*presenca) {
	type marco struct {
		t       time.Time
		entra   bool
		jogador string
	}
	var marcos []marco
	for _, s := range sessoes {
		marcos = append(marcos, marco{s.Inicio, true, s.Jogador}, marco{s.Fim, false, s.Jogador})
	}
	sort.SliceStable(marcos, func(i, j int) bool {
		if !marcos[i].t.Equal(marcos[j].t) {
			return marcos[i].t.Before(marcos[j].t)
		}
		return !marcos[i].entra && marcos[j].entra
	})
	ativos := map[string]int{}
	for i, m := range marcos {
		if i > 0 {
			dt := m.t.Sub(marcos[i-1].t)
			if dt > 0 {
				for nome := range ativos {
					switch {
					case len(ativos) >= pessoasNoEsquadrao:
						por[nome].esquadrao += dt
					case len(ativos) == 1:
						por[nome].sozinho += dt
					}
				}
			}
		}
		if m.entra {
			ativos[m.jogador]++
		} else if ativos[m.jogador]--; ativos[m.jogador] <= 0 {
			delete(ativos, m.jogador)
		}
	}
}

// maiorSequencia: o maior número de dias seguidos no conjunto ("2026-11-01").
func maiorSequencia(dias map[string]bool) int {
	maior := 0
	for d := range dias {
		dia, err := time.Parse(time.DateOnly, d)
		if err != nil || dias[dia.AddDate(0, 0, -1).Format(time.DateOnly)] {
			continue // não é o começo de uma sequência
		}
		n := 1
		for dias[dia.AddDate(0, 0, n).Format(time.DateOnly)] {
			n++
		}
		if n > maior {
			maior = n
		}
	}
	return maior
}

// onlineEntre soma o tempo online do jogador entre a e b.
func onlineEntre(sessoes []Sessao, jogador string, a, b time.Time) time.Duration {
	var total time.Duration
	for _, s := range sessoes {
		if s.Jogador != jogador {
			continue
		}
		ini, fim := s.Inicio, s.Fim
		if ini.Before(a) {
			ini = a
		}
		if fim.After(b) {
			fim = b
		}
		if fim.After(ini) {
			total += fim.Sub(ini)
		}
	}
	return total
}

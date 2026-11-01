package ranking

import "time"

// Desafio é a meta da semana (a mesma para todos). Troca toda segunda-feira
// à 0h (horário de Brasília), girando por uma lista fixa.
type Desafio struct {
	Icone     string    `json:"icone"`
	Titulo    string    `json:"titulo"`
	Descricao string    `json:"descricao"`
	Meta      int       `json:"meta"`
	Unidade   string    `json:"unidade"`
	Inicio    time.Time `json:"inicio"`
	Fim       time.Time `json:"fim"`
	Pontos    int       `json:"pontos"`
}

// ProgressoDesafio é como o jogador está no desafio desta semana.
type ProgressoDesafio struct {
	Atual int  `json:"atual"`
	Meta  int  `json:"meta"`
	Feito bool `json:"feito"`
}

// semana guarda o que cada jogador fez dentro de uma semana.
type semana struct {
	niveis       map[string]int // níveis ganhos por habilidade ([Habilidade][N] no PerkLog)
	mortes       int
	maiorVida    int // maior "Hours Survived" visto na semana
	cidadesNovas int // cidades que ele ainda não tinha visitado na temporada
}

type definicaoDesafio struct {
	icone, titulo, descricao, unidade string
	meta                              int
	medir                             func(s *semana, online time.Duration) int
}

func niveisEm(habilidades ...string) func(s *semana, _ time.Duration) int {
	return func(s *semana, _ time.Duration) int {
		n := 0
		for _, h := range habilidades {
			n += s.niveis[h]
		}
		return n
	}
}

const horasMinimasSemMorrer = 3

var desafios = []definicaoDesafio{
	{"🔨", "Mão na massa", "Suba 4 níveis em Carpintaria, Solda ou Eletricidade", "níveis", 4, niveisEm("Woodwork", "MetalWelding", "Electricity")},
	{"🎮", "Maratona da semana", "Jogue 8 horas nesta semana", "h", 8, func(_ *semana, online time.Duration) int { return int(online.Hours()) }},
	{"🛡️", "Ninguém cai", "Passe a semana sem morrer, jogando pelo menos 3h", "h", horasMinimasSemMorrer, func(s *semana, online time.Duration) int {
		if s.mortes > 0 {
			return 0
		}
		return int(online.Hours())
	}},
	{"🗺️", "Pé na estrada", "Visite uma cidade onde você ainda não tinha estado", "cidade", 1, func(s *semana, _ time.Duration) int { return s.cidadesNovas }},
	{"🎯", "Treino de tiro", "Suba 3 níveis em Pontaria ou Recarga", "níveis", 3, niveisEm("Aiming", "Reloading")},
	{"📚", "Aprendizado", "Suba 6 níveis em qualquer habilidade", "níveis", 6, func(s *semana, _ time.Duration) int {
		n := 0
		for _, v := range s.niveis {
			n += v
		}
		return n
	}},
	{"⏳", "Dois dias de pé", "Chegue a 48h numa vida só durante a semana", "h", 48, func(s *semana, _ time.Duration) int { return s.maiorVida }},
}

// inicioDaSemana: segunda-feira à 0h (Brasília) da semana de t.
func inicioDaSemana(t time.Time) time.Time {
	l := t.In(fusoJogadores)
	dias := (int(l.Weekday()) + 6) % 7 // segunda = 0
	return time.Date(l.Year(), l.Month(), l.Day()-dias, 0, 0, 0, 0, fusoJogadores)
}

// referenciaSemanas é uma segunda-feira qualquer, para numerar as semanas.
var referenciaSemanas = time.Date(2026, 1, 5, 0, 0, 0, 0, fusoJogadores)

func desafioDaSemana(inicio time.Time) definicaoDesafio {
	n := int(inicio.Sub(referenciaSemanas).Hours()/24/7 + 0.5)
	i := n % len(desafios)
	if i < 0 {
		i += len(desafios)
	}
	return desafios[i]
}

func desafioPublico(inicio time.Time) *Desafio {
	d := desafioDaSemana(inicio)
	return &Desafio{Icone: d.icone, Titulo: d.titulo, Descricao: d.descricao, Meta: d.meta, Unidade: d.unidade,
		Inicio: inicio, Fim: inicio.AddDate(0, 0, 7), Pontos: int(pontosPorDesafio)}
}

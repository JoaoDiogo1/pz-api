package ranking

import (
	"sort"
	"time"
)

// Ranking é a resposta de GET /ranking.
type Ranking struct {
	Desde         *time.Time     `json:"desde,omitempty"` // início da temporada; nil = desde sempre
	Jogadores     []Jogador      `json:"jogadores"`
	Especialistas []Especialista `json:"especialistas"`
	Mortes        []Morte        `json:"mortes"` // mural, da mais recente para a mais antiga (até 10)
	DiasSemMortes int            `json:"dias_sem_mortes"`
	Destaque      *Destaque      `json:"destaque_semana,omitempty"` // quem mais subiu níveis nos últimos 7 dias
	Patentes      []Patente      `json:"patentes"`                  // todas, com o que cada uma exige
	Regras        []string       `json:"regras"`                    // como os pontos são contados
	CalculadoEm   time.Time      `json:"calculado_em"`
}

// Destaque é quem mais ganhou níveis de habilidade na última semana.
type Destaque struct {
	Jogadores []string `json:"jogadores"`
	Niveis    int      `json:"niveis"`
}

// Jogador resume um jogador na temporada.
type Jogador struct {
	Nome       string    `json:"nome"`
	HorasVivo  int       `json:"horas_vivo"` // vida atual (zera ao morrer)
	MaiorVida  int       `json:"maior_vida"` // maior número de horas numa vida só
	Vivo       bool      `json:"vivo"`       // a última coisa registrada não foi uma morte
	Mortes     int       `json:"mortes"`
	SomaNiveis int       `json:"soma_niveis"` // soma das habilidades (sem Condição Física e Força)
	UltimaVez  time.Time `json:"ultima_vez"`

	// Progresso (progresso.go).
	Pontos          int         `json:"pontos"`
	Conta           []Parcela   `json:"conta"`   // de onde vieram os pontos
	Titulos         []string    `json:"titulos"` // habilidades em que é especialista
	Patente         Patente     `json:"patente"`
	Proxima         *Patente    `json:"proxima,omitempty"` // nil = já está na última
	Conquistas      []Conquista `json:"conquistas"`
	TotalConquistas int         `json:"total_conquistas"`
	NiveisSemana    int         `json:"niveis_semana"` // níveis ganhos nos últimos 7 dias

	habilidades map[string]int
	baseSemana  int  // soma de níveis no começo da janela de 7 dias
	temBase     bool // baseSemana já foi definida
}

// Especialista é quem tem o maior nível numa habilidade (empates entram juntos).
type Especialista struct {
	Habilidade string   `json:"habilidade"`
	Rotulo     string   `json:"rotulo"`
	Nivel      int      `json:"nivel"`
	Jogadores  []string `json:"jogadores"`
}

// Morte é uma linha do mural.
type Morte struct {
	Jogador string    `json:"jogador"`
	Quando  time.Time `json:"quando"`
	Horas   int       `json:"horas"` // quanto tempo aquela vida durou
}

// Condição Física e Força começam em 5 para todo mundo: só contam para
// especialista acima disso, e ficam fora da soma de níveis.
var nivelInicial = map[string]int{"Fitness": 5, "Strength": 5}

const maxMortesNoMural = 10

// Especialista só a partir do nível 3: nível 1 ou 2 quase todo mundo tem
// pela profissão, e daria título de graça.
const nivelMinimoEspecialista = 3

// Montar junta as linhas (em ordem cronológica) num ranking. desde é o
// início da temporada (zero = sem temporada) e agora, o momento do cálculo.
func Montar(linhas []Linha, desde, agora time.Time) Ranking {
	por := map[string]*Jogador{}
	var mortes []Morte
	inicioSemana := agora.Add(-7 * 24 * time.Hour)
	for _, l := range linhas {
		j := por[l.Jogador]
		if j == nil {
			j = &Jogador{Nome: l.Jogador, habilidades: map[string]int{}}
			por[l.Jogador] = j
		}
		if l.Quando.After(j.UltimaVez) {
			j.UltimaVez = l.Quando
		}
		j.HorasVivo = l.Horas
		if l.Horas > j.MaiorVida {
			j.MaiorVida = l.Horas
		}
		switch l.Tipo {
		case Morreu:
			j.Vivo = false
			j.Mortes++
			mortes = append(mortes, Morte{Jogador: l.Jogador, Quando: l.Quando, Horas: l.Horas})
		case Habilidades, SubiuNivel:
			j.Vivo = true
			// Base da semana: a última foto antes da janela de 7 dias; se o
			// jogador só tem fotos dentro da janela, a primeira delas.
			dentro := !l.Quando.Before(inicioSemana)
			if dentro && !j.temBase && len(j.habilidades) > 0 {
				j.baseSemana, j.temBase = somaSemIniciais(j.habilidades), true
			}
			if l.Tipo == Habilidades {
				j.habilidades = map[string]int{}
			}
			for k, v := range l.Habilidades {
				j.habilidades[k] = v
			}
			switch {
			case !dentro:
				j.baseSemana = somaSemIniciais(j.habilidades)
			case !j.temBase:
				j.baseSemana, j.temBase = somaSemIniciais(j.habilidades), true
			}
		case Entrou:
			j.Vivo = true
		}
	}

	r := Ranking{Jogadores: []Jogador{}, Especialistas: []Especialista{}, Mortes: []Morte{}, Patentes: listaPatentes(), Regras: regrasDePontos(), CalculadoEm: agora}
	if !desde.IsZero() {
		d := desde
		r.Desde = &d
	}
	for _, j := range por {
		j.SomaNiveis = somaSemIniciais(j.habilidades)
		if ganho := j.SomaNiveis - j.baseSemana; ganho > 0 {
			j.NiveisSemana = ganho
		}
	}
	lista := make([]*Jogador, 0, len(por))
	for _, j := range por {
		lista = append(lista, j)
	}
	r.Especialistas = especialistas(lista)
	for _, e := range r.Especialistas {
		for _, nome := range e.Jogadores {
			por[nome].Titulos = append(por[nome].Titulos, e.Rotulo)
		}
	}
	for _, j := range lista {
		if j.Titulos == nil {
			j.Titulos = []string{}
		}
		calcularPontos(j)
		calcularPatente(j)
		calcularConquistas(j)
		r.Jogadores = append(r.Jogadores, *j)
	}
	sort.Slice(r.Jogadores, func(a, b int) bool {
		x, y := r.Jogadores[a], r.Jogadores[b]
		if x.Pontos != y.Pontos {
			return x.Pontos > y.Pontos
		}
		return x.Nome < y.Nome
	})
	r.Destaque = destaqueDaSemana(r.Jogadores)

	for i := len(mortes) - 1; i >= 0 && len(r.Mortes) < maxMortesNoMural; i-- {
		r.Mortes = append(r.Mortes, mortes[i])
	}

	// Placa "estamos há N dias sem mortes": conta desde a última morte; sem
	// morte, desde o início da temporada (ou a primeira linha lida).
	referencia := desde
	if len(mortes) > 0 {
		referencia = mortes[len(mortes)-1].Quando
	} else if referencia.IsZero() && len(linhas) > 0 {
		referencia = linhas[0].Quando
	}
	if !referencia.IsZero() && agora.After(referencia) {
		r.DiasSemMortes = int(agora.Sub(referencia).Hours() / 24)
	}
	return r
}

func destaqueDaSemana(jogadores []Jogador) *Destaque {
	var d *Destaque
	for _, j := range jogadores {
		switch {
		case j.NiveisSemana <= 0:
		case d == nil || j.NiveisSemana > d.Niveis:
			d = &Destaque{Jogadores: []string{j.Nome}, Niveis: j.NiveisSemana}
		case j.NiveisSemana == d.Niveis:
			d.Jogadores = append(d.Jogadores, j.Nome)
		}
	}
	if d != nil {
		sort.Strings(d.Jogadores)
	}
	return d
}

func especialistas(jogadores []*Jogador) []Especialista {
	melhor := map[string]*Especialista{}
	for _, j := range jogadores {
		for hab, nivel := range j.habilidades {
			if nivel <= nivelInicial[hab] || nivel < nivelMinimoEspecialista {
				continue
			}
			e := melhor[hab]
			switch {
			case e == nil || nivel > e.Nivel:
				melhor[hab] = &Especialista{Habilidade: hab, Rotulo: rotulo(hab), Nivel: nivel, Jogadores: []string{j.Nome}}
			case nivel == e.Nivel:
				e.Jogadores = append(e.Jogadores, j.Nome)
			}
		}
	}
	lista := []Especialista{}
	for _, e := range melhor {
		sort.Strings(e.Jogadores)
		lista = append(lista, *e)
	}
	sort.Slice(lista, func(a, b int) bool {
		if lista[a].Nivel != lista[b].Nivel {
			return lista[a].Nivel > lista[b].Nivel
		}
		return lista[a].Rotulo < lista[b].Rotulo
	})
	return lista
}

var rotulos = map[string]string{
	"Cooking": "Culinária", "Fitness": "Condição Física", "Strength": "Força",
	"Blunt": "Contundente longo", "SmallBlunt": "Contundente curto", "Axe": "Machado",
	"LongBlade": "Lâmina longa", "SmallBlade": "Lâmina curta", "Spear": "Lança",
	"Maintenance": "Manutenção", "Lightfoot": "Pés leves", "Nimble": "Agilidade",
	"Sprinting": "Corrida", "Sneak": "Furtividade", "Woodwork": "Carpintaria",
	"Aiming": "Pontaria", "Reloading": "Recarga", "Farming": "Agricultura",
	"Fishing": "Pesca", "Trapping": "Armadilhas", "PlantScavenging": "Coleta",
	"Doctor": "Primeiros socorros", "Electricity": "Eletricidade", "Blacksmith": "Ferraria",
	"MetalWelding": "Solda", "Mechanics": "Mecânica", "Tailoring": "Costura",
	"Tracking": "Rastreamento", "Husbandry": "Pecuária", "FlintKnapping": "Lascar pedra",
	"Masonry": "Alvenaria", "Pottery": "Cerâmica", "Carving": "Entalhe",
	"Butchering": "Açougue", "Glassmaking": "Vidraria",
}

func rotulo(habilidade string) string {
	if r, ok := rotulos[habilidade]; ok {
		return r
	}
	return habilidade
}

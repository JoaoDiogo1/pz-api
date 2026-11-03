package ranking

import (
	"fmt"
	"time"
)

// Níveis das trilhas de medalhas.
var nomesNivel = []string{"", "Bronze", "Prata", "Ouro", "Diamante"}

// Pontos da medalha mais alta de cada trilha (só a mais alta conta).
var pontosNivel = []float64{0, 10, 25, 50, 100}

// Trilha é uma medalha em níveis: bronze, prata, ouro e diamante.
type Trilha struct {
	ID        string `json:"id"`
	Nome      string `json:"nome"`
	Icone     string `json:"icone"`
	Descricao string `json:"descricao"` // o que é medido
	Unidade   string `json:"unidade"`
	Valor     int    `json:"valor"` // quanto o jogador tem hoje
	Metas     []int  `json:"metas"` // bronze, prata, ouro, diamante
	Nivel     int    `json:"nivel"` // 0 = nenhuma, 1 = bronze ... 4 = diamante
	NomeNivel string `json:"nome_nivel,omitempty"`
	Raridade  int    `json:"raridade"`        // % dos jogadores com este nível ou mais (0 sem nível)
	Admin     bool   `json:"admin,omitempty"` // nível dado pelo admin (acima do que o log mostra)
}

type definicaoTrilha struct {
	id, nome, icone, descricao, unidade string
	metas                               []int
	valor                               func(j *Jogador) int
}

// somaHabilidades soma os níveis de várias habilidades.
func somaHabilidades(nomes ...string) func(j *Jogador) int {
	return func(j *Jogador) int {
		s := 0
		for _, n := range nomes {
			s += j.habilidades[n]
		}
		return s
	}
}

var trilhas = []definicaoTrilha{
	{"sobrevivente", "Sobrevivente", "⏳", "Maior vida sem morrer", "h", []int{24, 168, 720, 2160}, func(j *Jogador) int { return j.MaiorVida }},
	{"dedicado", "Dedicado", "🎮", "Horas online na temporada", "h", []int{10, 50, 100, 250}, func(j *Jogador) int { return int(j.HorasOnline) }},
	{"constante", "Constante", "🔥", "Dias seguidos jogando", "dias", []int{3, 7, 15, 30}, func(j *Jogador) int { return j.DiasSeguidos }},
	{"atirador", "Atirador", "🎯", "Pontaria + Recarga", "níveis", []int{4, 8, 12, 18}, somaHabilidades("Aiming", "Reloading")},
	{"combatente", "Combatente", "🪓", "Armas corpo a corpo + Manutenção", "níveis", []int{6, 12, 20, 30}, somaHabilidades("Axe", "Blunt", "SmallBlunt", "LongBlade", "SmallBlade", "Spear", "Maintenance")},
	{"engenheiro", "Engenheiro", "🔨", "Carpintaria + Solda + Eletricidade", "níveis", []int{5, 10, 16, 24}, somaHabilidades("Woodwork", "MetalWelding", "Electricity")},
	{"medico", "Médico de campo", "🩺", "Primeiros socorros", "níveis", []int{3, 5, 7, 10}, somaHabilidades("Doctor")},
	{"mateiro", "Mateiro", "🌲", "Coleta + Armadilhas + Pesca", "níveis", []int{5, 10, 16, 24}, somaHabilidades("PlantScavenging", "Trapping", "Fishing")},
	{"fazendeiro", "Fazendeiro", "🌾", "Agricultura + Pecuária", "níveis", []int{4, 8, 12, 18}, somaHabilidades("Farming", "Husbandry")},
	{"mecanico", "Mecânico", "🔧", "Mecânica", "níveis", []int{3, 5, 7, 10}, somaHabilidades("Mechanics")},
	{"chef", "Chef", "🍳", "Culinária", "níveis", []int{3, 5, 7, 10}, somaHabilidades("Cooking")},
	{"sombra", "Sombra", "🥷", "Furtividade + Pés leves + Agilidade", "níveis", []int{5, 10, 16, 24}, somaHabilidades("Sneak", "Lightfoot", "Nimble")},
	{"explorador", "Explorador", "🗺️", "Cidades visitadas", "cidades", []int{2, 3, 4, len(cidades)}, func(j *Jogador) int { return len(j.Cidades) }},
	// Abates (mod PZ API Ponte; contagem do servidor).
	{"matador", "Matador", "🧟", "Zumbis mortos na temporada", "zumbis", []int{50, 250, 1000, 3000}, abate(func(a *Abates) int { return a.Zumbis })},
	{"ate-o-diabo", "Até o diabo tem medo", "😈", "Corredores mortos", "corredores", []int{5, 25, 100, 300}, abate(func(a *Abates) int { return a.Corredores })},
	{"cacador", "Caçador de NPCs", "🎯", "NPCs do A-Life mortos", "NPCs", []int{5, 20, 60, 150}, abate(func(a *Abates) int { return a.NPCs })},
	{"caba-macho", "Caba macho", "🥊", "Mortes no corpo a corpo (zumbis e NPCs)", "mortes", []int{30, 150, 600, 2000}, abate(func(a *Abates) int { return a.CorpoACorpo })},
	{"pistoleiro", "Pistoleiro", "🔫", "Mortes com arma de fogo (zumbis e NPCs)", "mortes", []int{20, 100, 400, 1200}, abate(func(a *Abates) int { return a.Fogo })},
}

// abate lê um contador dos abates do jogador (zero sem o mod).
func abate(f func(a *Abates) int) func(j *Jogador) int {
	return func(j *Jogador) int {
		if j.Abates == nil {
			return 0
		}
		return f(j.Abates)
	}
}

func calcularTrilhas(j *Jogador) {
	j.Trilhas = make([]Trilha, 0, len(trilhas))
	for _, d := range trilhas {
		t := Trilha{ID: d.id, Nome: d.nome, Icone: d.icone, Descricao: d.descricao, Unidade: d.unidade, Valor: d.valor(j), Metas: d.metas}
		for i, meta := range d.metas {
			if t.Valor >= meta {
				t.Nivel = i + 1
			}
		}
		t.NomeNivel = nomesNivel[t.Nivel]
		j.Trilhas = append(j.Trilhas, t)
	}
}

// Especiais: medalhas que se ganham uma vez, cada uma com o seu valor. As
// engraçadas não dão pontos.
const (
	horasPrimeiroDiaRuim  = 24
	mortesColecionador    = 5
	horasOnlineImortal    = 20
	horasMaratona         = 4
	minutosEsquadrao      = 60
	horasLoboSolitario    = 10
	habilidadesPauPraToda = 8
	nivelPauPraTodaObra   = 5
	pontosPorCidade       = 15.0
	pontosPorDesafio      = 40.0
	maxVidasNaFicha       = 10
	maxAcontecimentos     = 50
	nivelParaLinhaDoTempo = 5
)

type definicaoEspecial struct {
	id, nome, icone, descricao string
	pontos                     int // 0 = engraçada, só pela glória
	obtida                     func(j *Jogador) bool
}

var especiais = []definicaoEspecial{
	{"campeao", "Campeão", "🏆", "Terminar uma temporada em 1º lugar", 80, func(j *Jogador) bool { return j.melhorPosicao == 1 }},
	{"podio", "Pódio", "🥉", "Terminar uma temporada entre os 3 primeiros", 40, func(j *Jogador) bool { return j.melhorPosicao >= 1 && j.melhorPosicao <= 3 }},
	{"imortal", "Imortal", "🛡️", fmt.Sprintf("Nenhuma morte na temporada, com %dh online ou mais", horasOnlineImortal), 50, func(j *Jogador) bool { return j.Mortes == 0 && j.HorasOnline >= horasOnlineImortal }},
	{"louisville", "Turista em Louisville", "🏙️", "Pisar em Louisville, a cidade mais perigosa do mapa", 20, func(j *Jogador) bool { return contem(j.Cidades, cidadeMaisPerigosa) }},
	{"longe-de-casa", "Morreu longe de casa", "⚰️", "Morrer numa cidade diferente daquela em que a vida começou", 10, func(j *Jogador) bool { return j.morreuLonge }},
	{"coruja", "Coruja", "🦉", "Jogar entre meia-noite e 5h (horário de Brasília)", 12, func(j *Jogador) bool { return j.coruja }},
	{"maratonista", "Maratonista", "🏃", fmt.Sprintf("Uma sessão de %dh seguidas", horasMaratona), 18, func(j *Jogador) bool { return j.MaiorSessaoMin >= horasMaratona*60 }},
	{"esquadrao", "Esquadrão", "👥", fmt.Sprintf("Jogar %d min com pelo menos 3 amigos online junto", minutosEsquadrao), 25, func(j *Jogador) bool { return j.esquadraoMin >= minutosEsquadrao }},
	{"lobo-solitario", "Lobo solitário", "🐺", fmt.Sprintf("%dh sozinho no servidor", horasLoboSolitario), 15, func(j *Jogador) bool { return j.sozinhoMin >= horasLoboSolitario*60 }},
	{"pau-pra-toda-obra", "Pau pra toda obra", "🧰", fmt.Sprintf("Nível %d em %d habilidades diferentes", nivelPauPraTodaObra, habilidadesPauPraToda), 30, func(j *Jogador) bool {
		return contarHabilidades(j, nivelPauPraTodaObra) >= habilidadesPauPraToda
	}},
	{"primeiro-dia-ruim", "Primeiro dia ruim", "💀", fmt.Sprintf("Morrer antes de completar %dh de vida", horasPrimeiroDiaRuim), 0, func(j *Jogador) bool { return j.morreuCedo }},
	{"lapides", "Colecionador de lápides", "🪦", fmt.Sprintf("%d mortes na temporada", mortesColecionador), 0, func(j *Jogador) bool { return j.Mortes >= mortesColecionador }},
}

func calcularEspeciais(j *Jogador) {
	j.Especiais = make([]Conquista, 0, len(especiais))
	for _, e := range especiais {
		c := Conquista{ID: e.id, Nome: e.nome, Icone: e.icone, Descricao: e.descricao, Obtida: e.obtida(j), Pontos: e.pontos}
		j.Especiais = append(j.Especiais, c)
	}
}

// calcularRaridades diz, para cada medalha, quantos % dos jogadores têm ela
// (como as conquistas da Steam). Nas trilhas, conta quem tem o mesmo nível
// ou mais.
func calcularRaridades(jogadores []*Jogador) {
	total := len(jogadores)
	if total == 0 {
		return
	}
	pct := func(n int) int { return (n*100 + total/2) / total }
	nivelPor := map[string][]int{}
	obtidas := map[string]int{}
	for _, j := range jogadores {
		for _, t := range j.Trilhas {
			nivelPor[t.ID] = append(nivelPor[t.ID], t.Nivel)
		}
		for _, lista := range [][]Conquista{j.Especiais, j.Conquistas} {
			for _, c := range lista {
				if c.Obtida {
					obtidas[c.ID]++
				}
			}
		}
	}
	for _, j := range jogadores {
		for i, t := range j.Trilhas {
			if t.Nivel == 0 {
				continue
			}
			n := 0
			for _, outro := range nivelPor[t.ID] {
				if outro >= t.Nivel {
					n++
				}
			}
			j.Trilhas[i].Raridade = pct(n)
		}
		for _, lista := range [][]Conquista{j.Especiais, j.Conquistas} {
			for i := range lista {
				lista[i].Raridade = pct(obtidas[lista[i].ID])
			}
		}
	}
}

// Podio é o resultado final de uma temporada encerrada (Hall da fama).
type Podio struct {
	Temporada string     `json:"temporada"`
	Fim       time.Time  `json:"fim"`
	Jogadores []string   `json:"jogadores"`           // 1º, 2º e 3º (pode ter menos)
	Lendarios []Lendario `json:"lendarios,omitempty"` // quem ganhou uma condecoração lendária
}

// Lendario é uma condecoração lendária guardada no Hall da fama.
type Lendario struct {
	Jogador string `json:"jogador"`
	Nome    string `json:"nome"`
	Icone   string `json:"icone"`
	Motivo  string `json:"motivo,omitempty"`
}

// Visual é como o admin quer que o nome do jogador apareça. Campo vazio =
// automático (segue as condecorações).
type Visual struct {
	Cor    string   `json:"cor,omitempty"`
	Efeito string   `json:"efeito,omitempty"`
	Emojis []string `json:"emojis,omitempty"`
	Titulo string   `json:"titulo,omitempty"`
}

// Extras são dados que não vêm do log: as medalhas dadas pelo admin, o
// visual de cada nome e os pódios das temporadas encerradas (banco da API).
type Extras struct {
	Concedidas []Concedida
	Visuais    map[string]Visual // chave: nome em minúsculas
	Podios     []Podio
	Eventos    []EventoJogo          // mod PZ API Ponte (pzapi_eventos.log)
	Fotos      map[string]FotoResumo // mod PZ API Ponte (pzapi_fotos.json), chave: nome no jogo
}

func contem(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

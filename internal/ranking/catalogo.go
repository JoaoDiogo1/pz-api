package ranking

import (
	"fmt"
	"strings"
	"time"
)

// Raridades das condecorações dadas pelo admin. A ordem de força (para a cor
// do nome e os selos ao lado dele) está em forcaRaridade.
const (
	RaridadeComum           = "comum"
	RaridadeRara            = "rara"
	RaridadeEpica           = "epica"
	RaridadeLendaria        = "lendaria"
	RaridadeZoeira          = "zoeira"
	RaridadeSombria         = "sombria" // sombria comum
	RaridadeSombriaRara     = "sombria-rara"
	RaridadeSombriaEpica    = "sombria-epica"
	RaridadeLendariaSombria = "lendaria-sombria"
	RaridadeSombriaZoeira   = "sombria-zoeira"
)

// Lados do "Caminho" do jogador.
const (
	LadoHeroico = "heroico"
	LadoSombrio = "sombrio"
)

// forcaRaridade: quanto maior, mais importante (cor do nome e ordem dos selos).
var forcaRaridade = map[string]int{
	RaridadeZoeira: 1, RaridadeSombriaZoeira: 1, RaridadeComum: 2, RaridadeSombria: 2,
	RaridadeRara: 3, RaridadeSombriaRara: 3, RaridadeEpica: 5, RaridadeSombriaEpica: 5,
	RaridadeLendaria: 6, RaridadeLendariaSombria: 6,
}

// Lendárias pedem motivo: são o maior feito (ou o maior temor) da temporada.
func raridadePedeMotivo(r string) bool {
	return r == RaridadeLendaria || r == RaridadeLendariaSombria
}

// ItemCatalogo é uma medalha do catálogo (GET /ranking, campo catalogo).
type ItemCatalogo struct {
	ID         string `json:"id"` // "heroico:heroi", "trilha:atirador", "conquista:mestre"...
	Grupo      string `json:"grupo"`
	Nome       string `json:"nome"`
	Icone      string `json:"icone"`
	Descricao  string `json:"descricao"`
	Raridade   string `json:"raridade,omitempty"`
	Lado       string `json:"lado,omitempty"`
	Pontos     int    `json:"pontos"`
	Niveis     bool   `json:"niveis,omitempty"`     // trilha: o admin escolhe bronze..diamante
	Motivo     bool   `json:"motivo,omitempty"`     // motivo obrigatório
	Automatica string `json:"automatica,omitempty"` // regra com que o jogo dá sozinho (mod PZ API Ponte)
}

// Grupos do catálogo, na ordem da tela.
const (
	GrupoConquista = "conquista"
	GrupoTrilha    = "trilha"
	GrupoEspecial  = "especial"
	GrupoHeroico   = "heroico"
	GrupoSombrio   = "sombrio"
)

// Cada condecoração tem o seu valor, pelo tamanho do feito, dentro da faixa
// da raridade: comum 10-18, rara 25-40, épica 55-80, lendária 150, zoeira 0.
type definicaoCondecoracao struct {
	id, nome, icone, descricao, raridade string
	pontos                               int
}

var heroicas = []definicaoCondecoracao{
	{"olho-de-aguia", "Olho de Águia", "🎯", "Tiro certeiro que salvou o grupo", RaridadeComum, 18},
	{"anjo-da-guarda", "Anjo da Guarda", "🩹", "Tratou ou carregou um ferido", RaridadeComum, 15},
	{"provedor", "Provedor", "📦", "Trouxe loot ou munição para todos", RaridadeComum, 12},
	{"mao-na-graxa", "Mão na Graxa", "🔧", "Consertou ou achou um carro para o grupo", RaridadeComum, 10},
	{"heroi", "Herói", "🦸", "Salvou um amigo da morte", RaridadeRara, 40},
	{"muralha", "Muralha", "🛡️", "Segurou a defesa da base num ataque", RaridadeRara, 35},
	{"piloto-de-fuga", "Piloto de Fuga", "🚗", "Tirou o grupo de uma emboscada", RaridadeRara, 30},
	{"sabotador", "Sabotador", "📻", "Destruiu o rádio de uma base inimiga", RaridadeRara, 25},
	{"libertador", "Libertador", "🏚️", "Tomou uma base inimiga inteira", RaridadeEpica, 70},
	{"lider-de-esquadrao", "Líder de Esquadrão", "👑", "Comandou o grupo numa operação que deu certo", RaridadeEpica, 55},
	{"sobrevivente-impossivel", "Sobrevivente Impossível", "💀", "Escapou sozinho de uma situação perdida", RaridadeEpica, 80},
	{"honra", "Medalha de Honra", "🎖️", "O maior feito heroico da temporada", RaridadeLendaria, 150},
	{"fogo-amigo", "Fogo Amigo", "🤡", "Acertou um aliado", RaridadeZoeira, 0},
	{"fujao", "Fujão", "🐔", "Largou o grupo e correu", RaridadeZoeira, 0},
	{"barbeiro", "Barbeiro", "🚧", "Destruiu um carro do grupo", RaridadeZoeira, 0},
	{"isca-de-zumbi", "Isca de Zumbi", "🍖", "Atraiu uma horda para todo mundo", RaridadeZoeira, 0},
}

var sombrias = []definicaoCondecoracao{
	{"ceifador", "Ceifador", "☠️", "Venceu um confronto: derrubou um jogador ou um grupo de NPCs", RaridadeSombriaEpica, 65},
	{"banho-de-sangue", "Banho de Sangue", "🩸", "Eliminou um grupo inteiro de NPCs sozinho", RaridadeSombriaEpica, 75},
	{"roleta-russa", "Roleta Russa", "🎲", "Entrou numa situação suicida e saiu vivo", RaridadeSombriaEpica, 55},
	{"mordido-e-de-pe", "Mordido e de Pé", "🧟", "Foi mordido, amputou e continuou lutando", RaridadeSombriaRara, 35},
	{"cacador-noturno", "Caçador Noturno", "🌑", "Atacou na escuridão, sem lanterna", RaridadeSombria, 15},
	{"emboscador", "Emboscador", "🕷️", "Armou uma emboscada que pegou o inimigo desprevenido", RaridadeSombria, 18},
	{"fantasma", "Fantasma", "👁️", "Entrou e saiu de uma base inimiga sem ser visto", RaridadeSombriaRara, 30},
	{"adrenalina", "Adrenalina", "💉", "Lutou até o fim quase sem vida", RaridadeSombriaRara, 25},
	{"kamikaze", "Kamikaze", "🔥", "Se jogou na horda para abrir caminho ao grupo", RaridadeSombriaRara, 38},
	{"fora-da-lei", "Fora da Lei", "🏴", "Virou \"Outlaw\" para os NPCs e assumiu", RaridadeSombria, 10},
	{"justiceiro", "Justiceiro", "⚖️", "Puniu quem traiu o grupo", RaridadeSombriaRara, 28},
	{"marca-do-ceifador", "A Marca do Ceifador", "💀", "O jogador mais temido da temporada", RaridadeLendariaSombria, 150},
	{"traidor", "Traidor", "🗡️", "Atacou o próprio grupo", RaridadeSombriaZoeira, 0},
	{"alvo-ambulante", "Alvo Ambulante", "🎯", "Virou a vítima favorita de todo mundo", RaridadeSombriaZoeira, 0},
}

// Catalogo devolve todas as medalhas, na ordem da tela: conquistas, trilhas,
// especiais, heroicas e sombrias. O admin pode conceder qualquer uma.
func Catalogo() []ItemCatalogo {
	var lista []ItemCatalogo
	for _, c := range conquistas {
		lista = append(lista, ItemCatalogo{ID: GrupoConquista + ":" + c.id, Grupo: GrupoConquista, Nome: c.nome, Icone: c.icone, Descricao: c.descricao})
	}
	for _, t := range trilhas {
		metas := make([]string, len(t.metas))
		for i, m := range t.metas {
			metas[i] = fmt.Sprint(m)
		}
		lista = append(lista, ItemCatalogo{ID: GrupoTrilha + ":" + t.id, Grupo: GrupoTrilha, Nome: t.nome, Icone: t.icone,
			Descricao: fmt.Sprintf("%s (%s %s)", t.descricao, strings.Join(metas, " · "), t.unidade), Pontos: int(pontosNivel[4]), Niveis: true})
	}
	for _, e := range especiais {
		lista = append(lista, ItemCatalogo{ID: GrupoEspecial + ":" + e.id, Grupo: GrupoEspecial, Nome: e.nome, Icone: e.icone, Descricao: e.descricao, Pontos: e.pontos})
	}
	for _, grupo := range []struct {
		nome, lado string
		defs       []definicaoCondecoracao
	}{{GrupoHeroico, LadoHeroico, heroicas}, {GrupoSombrio, LadoSombrio, sombrias}} {
		for _, d := range grupo.defs {
			lista = append(lista, ItemCatalogo{ID: grupo.nome + ":" + d.id, Grupo: grupo.nome, Nome: d.nome, Icone: d.icone, Descricao: d.descricao,
				Raridade: d.raridade, Lado: grupo.lado, Pontos: d.pontos, Motivo: raridadePedeMotivo(d.raridade),
				Automatica: regraAutomatica[grupo.nome+":"+d.id]})
		}
	}
	return lista
}

// BuscarNoCatalogo acha uma medalha pelo id ("heroico:heroi").
func BuscarNoCatalogo(id string) (ItemCatalogo, bool) {
	it, ok := catalogoPorID[id]
	return it, ok
}

var catalogoPorID = func() map[string]ItemCatalogo {
	m := map[string]ItemCatalogo{}
	for _, it := range Catalogo() {
		m[it.ID] = it
	}
	return m
}()

// Concedida é uma medalha dada pelo admin (vem do banco).
type Concedida struct {
	ID      int64     `json:"id"`
	Jogador string    `json:"jogador"`
	Medalha string    `json:"medalha"` // id do catálogo
	Nivel   int       `json:"nivel,omitempty"`
	Motivo  string    `json:"motivo,omitempty"`
	Por     string    `json:"por"`
	Quando  time.Time `json:"quando"`
}

// Condecoracao é uma condecoração heroica ou sombria na vitrine do jogador.
type Condecoracao struct {
	ID        int64     `json:"id"`
	Medalha   string    `json:"medalha"`
	Nome      string    `json:"nome"`
	Icone     string    `json:"icone"`
	Raridade  string    `json:"raridade"`
	Lado      string    `json:"lado"`
	Pontos    int       `json:"pontos"`
	Motivo    string    `json:"motivo,omitempty"`
	Por       string    `json:"por"`
	Quando    time.Time `json:"quando"`
	Descricao string    `json:"descricao"`
}

// Paleta e efeitos que o admin pode escolher para o nome (Visual).
var (
	CoresPermitidas   = []string{"branco", "verde", "azul", "ciano", "roxo", "rosa", "amarelo", "laranja", "vermelho", "cinza"}
	EfeitosPermitidos = []string{"nenhum", "brilho", "dourado", "sangue", "arco-iris", "pulsando"}
	// EmojisPermitidos: os ícones do catálogo e mais alguns temáticos.
	EmojisPermitidos = emojisPermitidos()
)

const MaxEmojis = 3

func emojisPermitidos() []string {
	vistos := map[string]bool{}
	var lista []string
	add := func(e string) {
		if !vistos[e] {
			vistos[e] = true
			lista = append(lista, e)
		}
	}
	for _, it := range Catalogo() {
		add(it.Icone)
	}
	for _, e := range []string{"⚔️", "🐺", "🌙", "🍀", "⭐", "🔥", "❄️", "⚡", "🦅", "🐍", "🦂", "🪖", "🔪", "🧨", "🏹", "🩻", "😈", "👻", "🤠", "🧠"} {
		add(e)
	}
	return lista
}

func contemTexto(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

// CorValida, EfeitoValido e EmojiValido conferem o pedido do admin.
func CorValida(c string) bool    { return c == "" || contemTexto(CoresPermitidas, c) }
func EfeitoValido(e string) bool { return e == "" || contemTexto(EfeitosPermitidos, e) }
func EmojiValido(e string) bool  { return contemTexto(EmojisPermitidos, e) }

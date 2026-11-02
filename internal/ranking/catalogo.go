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
	RaridadeSombria         = "sombria"
	RaridadeLendariaSombria = "lendaria-sombria"
	RaridadeSombriaZoeira   = "sombria-zoeira"
)

// Lados do "Caminho" do jogador.
const (
	LadoHeroico = "heroico"
	LadoSombrio = "sombrio"
)

var pontosRaridade = map[string]int{
	RaridadeComum: 15, RaridadeRara: 30, RaridadeEpica: 60, RaridadeLendaria: 150,
	RaridadeSombria: 40, RaridadeLendariaSombria: 150,
}

// forcaRaridade: quanto maior, mais importante (cor do nome e ordem dos selos).
var forcaRaridade = map[string]int{
	RaridadeZoeira: 1, RaridadeSombriaZoeira: 1, RaridadeComum: 2, RaridadeRara: 3,
	RaridadeSombria: 4, RaridadeEpica: 5, RaridadeLendaria: 6, RaridadeLendariaSombria: 6,
}

// Lendárias pedem motivo: são o maior feito (ou o maior temor) da temporada.
func raridadePedeMotivo(r string) bool {
	return r == RaridadeLendaria || r == RaridadeLendariaSombria
}

// ItemCatalogo é uma medalha do catálogo (GET /ranking, campo catalogo).
type ItemCatalogo struct {
	ID        string `json:"id"` // "heroico:heroi", "trilha:atirador", "conquista:mestre"...
	Grupo     string `json:"grupo"`
	Nome      string `json:"nome"`
	Icone     string `json:"icone"`
	Descricao string `json:"descricao"`
	Raridade  string `json:"raridade,omitempty"`
	Lado      string `json:"lado,omitempty"`
	Pontos    int    `json:"pontos"`
	Niveis    bool   `json:"niveis,omitempty"` // trilha: o admin escolhe bronze..diamante
	Motivo    bool   `json:"motivo,omitempty"` // motivo obrigatório
}

// Grupos do catálogo, na ordem da tela.
const (
	GrupoConquista = "conquista"
	GrupoTrilha    = "trilha"
	GrupoEspecial  = "especial"
	GrupoHeroico   = "heroico"
	GrupoSombrio   = "sombrio"
)

type definicaoCondecoracao struct {
	id, nome, icone, descricao, raridade string
}

var heroicas = []definicaoCondecoracao{
	{"olho-de-aguia", "Olho de Águia", "🎯", "Tiro certeiro que salvou o grupo", RaridadeComum},
	{"anjo-da-guarda", "Anjo da Guarda", "🩹", "Tratou ou carregou um ferido", RaridadeComum},
	{"provedor", "Provedor", "📦", "Trouxe loot ou munição para todos", RaridadeComum},
	{"mao-na-graxa", "Mão na Graxa", "🔧", "Consertou ou achou um carro para o grupo", RaridadeComum},
	{"heroi", "Herói", "🦸", "Salvou um amigo da morte", RaridadeRara},
	{"muralha", "Muralha", "🛡️", "Segurou a defesa da base num ataque", RaridadeRara},
	{"piloto-de-fuga", "Piloto de Fuga", "🚗", "Tirou o grupo de uma emboscada", RaridadeRara},
	{"sabotador", "Sabotador", "📻", "Destruiu o rádio de uma base inimiga", RaridadeRara},
	{"libertador", "Libertador", "🏚️", "Tomou uma base inimiga inteira", RaridadeEpica},
	{"lider-de-esquadrao", "Líder de Esquadrão", "👑", "Comandou o grupo numa operação que deu certo", RaridadeEpica},
	{"sobrevivente-impossivel", "Sobrevivente Impossível", "💀", "Escapou sozinho de uma situação perdida", RaridadeEpica},
	{"honra", "Medalha de Honra", "🎖️", "O maior feito heroico da temporada", RaridadeLendaria},
	{"fogo-amigo", "Fogo Amigo", "🤡", "Acertou um aliado", RaridadeZoeira},
	{"fujao", "Fujão", "🐔", "Largou o grupo e correu", RaridadeZoeira},
	{"barbeiro", "Barbeiro", "🚧", "Destruiu um carro do grupo", RaridadeZoeira},
	{"isca-de-zumbi", "Isca de Zumbi", "🍖", "Atraiu uma horda para todo mundo", RaridadeZoeira},
}

var sombrias = []definicaoCondecoracao{
	{"ceifador", "Ceifador", "☠️", "Derrubou outro jogador num confronto PvP", RaridadeSombria},
	{"banho-de-sangue", "Banho de Sangue", "🩸", "Eliminou um grupo inteiro de NPCs sozinho", RaridadeSombria},
	{"roleta-russa", "Roleta Russa", "🎲", "Entrou numa situação suicida e saiu vivo", RaridadeSombria},
	{"mordido-e-de-pe", "Mordido e de Pé", "🧟", "Foi mordido, amputou e continuou lutando", RaridadeSombria},
	{"cacador-noturno", "Caçador Noturno", "🌑", "Atacou na escuridão, sem lanterna", RaridadeSombria},
	{"emboscador", "Emboscador", "🕷️", "Armou uma emboscada que pegou o inimigo desprevenido", RaridadeSombria},
	{"fantasma", "Fantasma", "👁️", "Entrou e saiu de uma base inimiga sem ser visto", RaridadeSombria},
	{"adrenalina", "Adrenalina", "💉", "Lutou até o fim quase sem vida", RaridadeSombria},
	{"kamikaze", "Kamikaze", "🔥", "Se jogou na horda para abrir caminho ao grupo", RaridadeSombria},
	{"fora-da-lei", "Fora da Lei", "🏴", "Virou \"Outlaw\" para os NPCs e assumiu", RaridadeSombria},
	{"justiceiro", "Justiceiro", "⚖️", "Puniu quem traiu o grupo", RaridadeSombria},
	{"marca-do-ceifador", "A Marca do Ceifador", "💀", "O jogador mais temido da temporada", RaridadeLendariaSombria},
	{"traidor", "Traidor", "🗡️", "Atacou o próprio grupo", RaridadeSombriaZoeira},
	{"alvo-ambulante", "Alvo Ambulante", "🎯", "Virou a vítima favorita de todo mundo", RaridadeSombriaZoeira},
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
		p := int(pontosEspecial)
		if e.engracada {
			p = 0
		}
		lista = append(lista, ItemCatalogo{ID: GrupoEspecial + ":" + e.id, Grupo: GrupoEspecial, Nome: e.nome, Icone: e.icone, Descricao: e.descricao, Pontos: p})
	}
	for _, grupo := range []struct {
		nome, lado string
		defs       []definicaoCondecoracao
	}{{GrupoHeroico, LadoHeroico, heroicas}, {GrupoSombrio, LadoSombrio, sombrias}} {
		for _, d := range grupo.defs {
			lista = append(lista, ItemCatalogo{ID: grupo.nome + ":" + d.id, Grupo: grupo.nome, Nome: d.nome, Icone: d.icone, Descricao: d.descricao,
				Raridade: d.raridade, Lado: grupo.lado, Pontos: pontosRaridade[d.raridade], Motivo: raridadePedeMotivo(d.raridade)})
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

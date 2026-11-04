package ranking

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// OpcaoTag é uma tag que o jogador pode mostrar em cima do personagem, no
// jogo (mod PZ API Ponte). Só entra o que ele já conquistou.
type OpcaoTag struct {
	ID    string `json:"id"`    // "condecoracao:heroico:olho-de-aguia", "trilha:matador", "titulo"...
	Texto string `json:"texto"` // como aparece (no jogo vai sem acento)
	Cor   string `json:"cor"`   // uma de CoresPermitidas
	Grupo string `json:"grupo"` // titulo, condecoracao, trilha, especial, caminho, especialista, patente, conquista
	Pixel string `json:"pixel"` // ícone em pixel art do mod (IconesDoJogo)
}

// IconesDoJogo são os ícones em pixel art que o mod tem
// (media/textures/PzApiPonte/<nome>.png; desenhados por docs/arte/icones_do_jogo.py).
var IconesDoJogo = []string{"alvo", "carro", "caveira", "chave", "coroa", "cruz", "escudo", "estrela", "faca", "gota", "lua", "mapa", "medalha", "relogio", "risada", "zumbi"}

// pixelDoEmoji: o ícone do jogo que mais lembra o emoji da medalha.
var pixelDoEmoji = map[string]string{
	"🎯": "alvo", "🔫": "alvo", "🏹": "alvo", "🦅": "alvo",
	"🚗": "carro", "🚧": "carro",
	"💀": "caveira", "☠️": "caveira", "🎲": "caveira", "🏴": "caveira", "⚰️": "caveira", "🪦": "caveira", "🦂": "caveira", "🐍": "caveira",
	"🔧": "chave", "🔨": "chave", "🧰": "chave", "📻": "chave",
	"👑": "coroa", "🏆": "coroa", "🥉": "coroa", "🏚️": "coroa", "🪖": "coroa",
	"🩹": "cruz", "🩺": "cruz", "💉": "cruz", "🩻": "cruz",
	"🛡️": "escudo", "🦸": "escudo", "⚖️": "escudo", "👥": "escudo", "⚔️": "escudo",
	"⭐": "estrela", "🎓": "estrela", "📚": "estrela", "🧠": "estrela", "🍀": "estrela", "📈": "estrela", "⚡": "estrela", "🤠": "estrela",
	"🕷️": "faca", "🗡️": "faca", "🔪": "faca", "🔥": "faca", "🪓": "faca", "🥊": "faca", "🧨": "faca",
	"🩸": "gota",
	"🌑": "lua", "🌙": "lua", "🦉": "lua", "🥷": "lua", "👁️": "lua", "👻": "lua", "🐺": "lua",
	"🗺️": "mapa", "🧭": "mapa", "🏙️": "mapa", "👣": "mapa", "⛺": "mapa", "🌲": "mapa",
	"🎖️": "medalha", "📦": "medalha",
	"⏳": "relogio", "🎮": "relogio", "🏃": "relogio", "📅": "relogio", "🌅": "relogio",
	"🤡": "risada", "🐔": "risada",
	"🧟": "zumbi", "😈": "zumbi", "🍖": "zumbi",
}

func pixelDe(emoji, padrao string) string {
	if p, ok := pixelDoEmoji[emoji]; ok {
		return p
	}
	return padrao
}

// pixelDaCondecoracao: pelo emoji; sem par, caveira para as sombrias e medalha para as heroicas.
func pixelDaCondecoracao(emoji, lado string) string {
	if lado == LadoSombrio {
		return pixelDe(emoji, "caveira")
	}
	return pixelDe(emoji, "medalha")
}

// Escolhas especiais de tag (além do id de uma opção).
const (
	TagAutomatica = "auto"    // a melhor que o jogador tem (padrão)
	TagNenhuma    = "nenhuma" // não mostrar tag
)

// corDaRaridade: a cor da tag de cada condecoração.
var corDaRaridade = map[string]string{
	RaridadeComum:           "verde",
	RaridadeRara:            "azul",
	RaridadeEpica:           "roxo",
	RaridadeLendaria:        "amarelo",
	RaridadeZoeira:          "rosa",
	RaridadeSombria:         "cinza",
	RaridadeSombriaRara:     "laranja",
	RaridadeSombriaEpica:    "vermelho",
	RaridadeLendariaSombria: "vermelho",
	RaridadeSombriaZoeira:   "rosa",
}

// corDoNivel: bronze, prata, ouro e diamante.
var corDoNivel = []string{"branco", "laranja", "cinza", "amarelo", "ciano"}

// OpcoesDeTag lista as tags que o jogador pode escolher, das mais fortes
// para as mais simples.
func OpcoesDeTag(j Jogador) []OpcaoTag {
	opcoes := []OpcaoTag{}
	if t := strings.TrimSpace(j.Aparencia.Titulo); t != "" {
		cor := j.Aparencia.Cor
		if cor == "" {
			cor = "branco"
		}
		opcoes = append(opcoes, OpcaoTag{ID: "titulo", Texto: t, Cor: cor, Grupo: "titulo", Pixel: "estrela"})
	}
	conds := append([]Condecoracao(nil), j.Condecoracoes...)
	sort.SliceStable(conds, func(a, b int) bool { return forcaRaridade[conds[a].Raridade] > forcaRaridade[conds[b].Raridade] })
	vistas := map[string]bool{}
	for _, c := range conds {
		if vistas[c.Medalha] {
			continue
		}
		vistas[c.Medalha] = true
		opcoes = append(opcoes, OpcaoTag{ID: "condecoracao:" + c.Medalha, Texto: c.Nome, Cor: corOu(corDaRaridade[c.Raridade]), Grupo: "condecoracao", Pixel: pixelDaCondecoracao(c.Icone, c.Lado)})
	}
	trilhas := append([]Trilha(nil), j.Trilhas...)
	sort.SliceStable(trilhas, func(a, b int) bool { return trilhas[a].Nivel > trilhas[b].Nivel })
	for _, t := range trilhas {
		if t.Nivel <= 0 || t.Nivel >= len(corDoNivel) {
			continue
		}
		opcoes = append(opcoes, OpcaoTag{ID: "trilha:" + t.ID, Texto: strings.TrimSpace(t.Nome + " " + t.NomeNivel), Cor: corDoNivel[t.Nivel], Grupo: "trilha", Pixel: pixelDe(t.Icone, "estrela")})
	}
	for _, e := range j.Especiais {
		if e.Obtida {
			opcoes = append(opcoes, OpcaoTag{ID: "especial:" + e.ID, Texto: e.Nome, Cor: "ciano", Grupo: "especial", Pixel: pixelDe(e.Icone, "estrela")})
		}
	}
	if j.Caminho.Titulo != "" {
		cor, pixel := "roxo", "estrela"
		switch {
		case j.Caminho.Posicao <= caminhoHeroico:
			cor, pixel = "azul", "escudo"
		case j.Caminho.Posicao >= caminhoSombrio:
			cor, pixel = "vermelho", "caveira"
		}
		opcoes = append(opcoes, OpcaoTag{ID: "caminho", Texto: j.Caminho.Titulo, Cor: cor, Grupo: "caminho", Pixel: pixel})
	}
	for _, t := range j.Titulos {
		opcoes = append(opcoes, OpcaoTag{ID: "especialista:" + t, Texto: "Especialista: " + t, Cor: "ciano", Grupo: "especialista", Pixel: "estrela"})
	}
	if j.Patente.Nome != "" {
		opcoes = append(opcoes, OpcaoTag{ID: "patente", Texto: j.Patente.Nome, Cor: "branco", Grupo: "patente", Pixel: "coroa"})
	}
	for _, c := range j.Conquistas {
		if c.Obtida {
			opcoes = append(opcoes, OpcaoTag{ID: "conquista:" + c.ID, Texto: c.Nome, Cor: "branco", Grupo: "conquista", Pixel: pixelDe(c.Icone, "estrela")})
		}
	}
	return opcoes
}

func corOu(c string) string {
	if c == "" {
		return "branco"
	}
	return c
}

// TagValida diz se a escolha serve para o jogador agora: "auto", "nenhuma" ou
// uma das opções que ele tem.
func TagValida(j Jogador, escolha string) bool {
	if escolha == TagAutomatica || escolha == TagNenhuma {
		return true
	}
	for _, o := range OpcoesDeTag(j) {
		if o.ID == escolha {
			return true
		}
	}
	return false
}

// TagDoJogador resolve o que aparece em cima do personagem. Sem escolha (ou
// com uma escolha que ele não tem mais, por exemplo depois de uma temporada
// nova), vale a automática: o título dado pelo admin, senão a condecoração
// mais forte. ok = false: sem tag.
func TagDoJogador(j Jogador, escolha string) (OpcaoTag, bool) {
	if escolha == TagNenhuma {
		return OpcaoTag{}, false
	}
	opcoes := OpcoesDeTag(j)
	if escolha != "" && escolha != TagAutomatica {
		for _, o := range opcoes {
			if o.ID == escolha {
				return o, true
			}
		}
	}
	for _, o := range opcoes {
		if o.Grupo == "titulo" || o.Grupo == "condecoracao" {
			return o, true
		}
	}
	return OpcaoTag{}, false
}

// Conquistado é algo que o jogador já tem, com uma chave que não muda entre
// um cálculo e outro. O mod avisa no jogo quando aparece uma chave nova.
type Conquistado struct {
	Chave  string
	Texto  string
	Cor    string
	Chat   bool   // vale um anúncio no chat global (as comuns ficam só em cima da cabeça)
	Pixel  string // ícone do jogo (IconesDoJogo)
	Rotulo string // "RARA", "OURO", "ESPECIAL"... (o jogo mostra junto)
	Forca  int    // 1 a 4: quanto mais forte, mais chamativo o aviso no jogo
}

// rotuloDaRaridade e forcaDoAviso: o que o aviso no jogo mostra e o tamanho da festa.
var rotuloDaRaridade = map[string]string{
	RaridadeComum: "COMUM", RaridadeRara: "RARA", RaridadeEpica: "EPICA", RaridadeLendaria: "LENDARIA",
	RaridadeZoeira: "ZOEIRA", RaridadeSombria: "SOMBRIA", RaridadeSombriaRara: "SOMBRIA RARA",
	RaridadeSombriaEpica: "SOMBRIA EPICA", RaridadeLendariaSombria: "LENDARIA SOMBRIA", RaridadeSombriaZoeira: "ZOEIRA",
}

var forcaDoAviso = map[string]int{
	RaridadeComum: 1, RaridadeSombria: 1, RaridadeZoeira: 1, RaridadeSombriaZoeira: 1,
	RaridadeRara: 2, RaridadeSombriaRara: 2,
	RaridadeEpica: 3, RaridadeSombriaEpica: 3,
	RaridadeLendaria: 4, RaridadeLendariaSombria: 4,
}

var rotuloDoNivel = []string{"", "BRONZE", "PRATA", "OURO", "DIAMANTE"}

// ConquistadosDe lista as medalhas, níveis de trilha e a patente do jogador.
func ConquistadosDe(j Jogador) []Conquistado {
	var saida []Conquistado
	for _, c := range j.Condecoracoes {
		chave := "c|" + strconv.FormatInt(c.ID, 10)
		if c.ID <= 0 {
			// automáticas: no máximo 1 de cada por dia, e o id muda de um
			// cálculo para outro; a medalha e o dia não.
			chave = "c|" + c.Medalha + "|" + c.Quando.In(fusoJogadores).Format(time.DateOnly)
		}
		chat := c.Raridade != RaridadeComum && c.Raridade != RaridadeSombria
		forca := forcaDoAviso[c.Raridade]
		if forca == 0 {
			forca = 1
		}
		saida = append(saida, Conquistado{Chave: chave, Texto: c.Nome, Cor: corOu(corDaRaridade[c.Raridade]), Chat: chat,
			Pixel: pixelDaCondecoracao(c.Icone, c.Lado), Rotulo: rotuloDaRaridade[c.Raridade], Forca: forca})
	}
	for _, t := range j.Trilhas {
		for n := 1; n <= t.Nivel && n < len(corDoNivel); n++ {
			saida = append(saida, Conquistado{Chave: "t|" + t.ID + "|" + strconv.Itoa(n), Texto: strings.TrimSpace(t.Nome + " " + nomesNivel[n]), Cor: corDoNivel[n], Chat: n >= 3,
				Pixel: pixelDe(t.Icone, "estrela"), Rotulo: rotuloDoNivel[n], Forca: n})
		}
	}
	for _, e := range j.Especiais {
		if e.Obtida {
			saida = append(saida, Conquistado{Chave: "e|" + e.ID, Texto: e.Nome, Cor: "ciano", Chat: true, Pixel: pixelDe(e.Icone, "estrela"), Rotulo: "ESPECIAL", Forca: 2})
		}
	}
	for _, c := range j.Conquistas {
		if c.Obtida {
			saida = append(saida, Conquistado{Chave: "q|" + c.ID, Texto: c.Nome, Cor: "branco", Pixel: pixelDe(c.Icone, "estrela"), Rotulo: "CONQUISTA", Forca: 1})
		}
	}
	if j.Patente.Nome != "" {
		saida = append(saida, Conquistado{Chave: "p|" + j.Patente.Nome, Texto: j.Patente.Nome, Cor: "amarelo", Chat: true, Pixel: "coroa", Rotulo: "NOVA PATENTE", Forca: 3})
	}
	return saida
}

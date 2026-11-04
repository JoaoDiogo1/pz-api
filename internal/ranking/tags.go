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
		opcoes = append(opcoes, OpcaoTag{ID: "titulo", Texto: t, Cor: cor, Grupo: "titulo"})
	}
	conds := append([]Condecoracao(nil), j.Condecoracoes...)
	sort.SliceStable(conds, func(a, b int) bool { return forcaRaridade[conds[a].Raridade] > forcaRaridade[conds[b].Raridade] })
	vistas := map[string]bool{}
	for _, c := range conds {
		if vistas[c.Medalha] {
			continue
		}
		vistas[c.Medalha] = true
		opcoes = append(opcoes, OpcaoTag{ID: "condecoracao:" + c.Medalha, Texto: c.Nome, Cor: corOu(corDaRaridade[c.Raridade]), Grupo: "condecoracao"})
	}
	trilhas := append([]Trilha(nil), j.Trilhas...)
	sort.SliceStable(trilhas, func(a, b int) bool { return trilhas[a].Nivel > trilhas[b].Nivel })
	for _, t := range trilhas {
		if t.Nivel <= 0 || t.Nivel >= len(corDoNivel) {
			continue
		}
		opcoes = append(opcoes, OpcaoTag{ID: "trilha:" + t.ID, Texto: strings.TrimSpace(t.Nome + " " + t.NomeNivel), Cor: corDoNivel[t.Nivel], Grupo: "trilha"})
	}
	for _, e := range j.Especiais {
		if e.Obtida {
			opcoes = append(opcoes, OpcaoTag{ID: "especial:" + e.ID, Texto: e.Nome, Cor: "ciano", Grupo: "especial"})
		}
	}
	if j.Caminho.Titulo != "" {
		cor := "roxo"
		switch {
		case j.Caminho.Posicao <= caminhoHeroico:
			cor = "azul"
		case j.Caminho.Posicao >= caminhoSombrio:
			cor = "vermelho"
		}
		opcoes = append(opcoes, OpcaoTag{ID: "caminho", Texto: j.Caminho.Titulo, Cor: cor, Grupo: "caminho"})
	}
	for _, t := range j.Titulos {
		opcoes = append(opcoes, OpcaoTag{ID: "especialista:" + t, Texto: "Especialista: " + t, Cor: "ciano", Grupo: "especialista"})
	}
	if j.Patente.Nome != "" {
		opcoes = append(opcoes, OpcaoTag{ID: "patente", Texto: j.Patente.Nome, Cor: "branco", Grupo: "patente"})
	}
	for _, c := range j.Conquistas {
		if c.Obtida {
			opcoes = append(opcoes, OpcaoTag{ID: "conquista:" + c.ID, Texto: c.Nome, Cor: "branco", Grupo: "conquista"})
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
	Chave string
	Texto string
	Cor   string
	Chat  bool // vale um anúncio no chat global (as comuns ficam só em cima da cabeça)
}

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
		saida = append(saida, Conquistado{Chave: chave, Texto: c.Nome, Cor: corOu(corDaRaridade[c.Raridade]), Chat: chat})
	}
	for _, t := range j.Trilhas {
		for n := 1; n <= t.Nivel && n < len(corDoNivel); n++ {
			saida = append(saida, Conquistado{Chave: "t|" + t.ID + "|" + strconv.Itoa(n), Texto: strings.TrimSpace(t.Nome + " " + nomesNivel[n]), Cor: corDoNivel[n], Chat: n >= 3})
		}
	}
	for _, e := range j.Especiais {
		if e.Obtida {
			saida = append(saida, Conquistado{Chave: "e|" + e.ID, Texto: e.Nome, Cor: "ciano", Chat: true})
		}
	}
	for _, c := range j.Conquistas {
		if c.Obtida {
			saida = append(saida, Conquistado{Chave: "q|" + c.ID, Texto: c.Nome, Cor: "branco"})
		}
	}
	if j.Patente.Nome != "" {
		saida = append(saida, Conquistado{Chave: "p|" + j.Patente.Nome, Texto: "Patente " + j.Patente.Nome, Cor: "amarelo", Chat: true})
	}
	return saida
}

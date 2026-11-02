package ranking

import (
	"fmt"
	"sort"
	"strings"
)

// Aparencia é como o nome do jogador aparece no painel: cor, efeito, até 3
// emojis e um título. Vem das condecorações (automático) e do que o admin
// personalizou (Visual), que vale campo a campo.
type Aparencia struct {
	Cor           string   `json:"cor,omitempty"`    // CoresPermitidas; vazio = cor padrão
	Efeito        string   `json:"efeito,omitempty"` // EfeitosPermitidos; vazio = nenhum
	Emojis        []string `json:"emojis"`
	Titulo        string   `json:"titulo,omitempty"`
	Raridade      string   `json:"raridade,omitempty"` // a condecoração mais alta
	Personalizada bool     `json:"personalizada,omitempty"`
}

// Caminho mede para que lado o jogador pende: heroico ou sombrio.
type Caminho struct {
	Heroico int    `json:"heroico"` // pontos de condecorações heroicas
	Sombrio int    `json:"sombrio"` // pontos de condecorações sombrias
	Posicao int    `json:"posicao"` // 0 = todo herói, 50 = meio a meio, 100 = todo sombrio
	Titulo  string `json:"titulo,omitempty"`
}

// Cor automática do nome pela raridade mais alta. Sombria comum, sombria rara
// e zoeira não mudam a cor (ficam só nos selos).
var aparenciaRaridade = map[string][2]string{
	RaridadeComum:           {"verde", ""},
	RaridadeRara:            {"azul", ""},
	RaridadeEpica:           {"roxo", ""},
	RaridadeSombriaEpica:    {"vermelho", ""},
	RaridadeLendaria:        {"amarelo", "dourado"},
	RaridadeLendariaSombria: {"vermelho", "sangue"},
}

// Limites do Caminho.
const (
	caminhoHeroico = 30 // posição até aqui = Paladino
	caminhoSombrio = 70 // a partir daqui = Lenda Sombria
	maxDestaques   = 3
)

// aplicarConcedidas aplica as medalhas dadas pelo admin: condecorações vão
// para a vitrine; trilhas sobem de nível; especiais ficam obtidas.
func aplicarConcedidas(j *Jogador, lista []Concedida) {
	j.Condecoracoes = []Condecoracao{}
	for _, c := range lista {
		item, ok := BuscarNoCatalogo(c.Medalha)
		if !ok {
			continue
		}
		id := strings.TrimPrefix(c.Medalha, item.Grupo+":")
		switch item.Grupo {
		case GrupoHeroico, GrupoSombrio:
			j.Condecoracoes = append(j.Condecoracoes, Condecoracao{ID: c.ID, Medalha: c.Medalha, Nome: item.Nome, Icone: item.Icone,
				Raridade: item.Raridade, Lado: item.Lado, Pontos: item.Pontos, Motivo: c.Motivo, Por: c.Por, Quando: c.Quando, Descricao: item.Descricao})
		case GrupoTrilha:
			for i := range j.Trilhas {
				t := &j.Trilhas[i]
				if t.ID == id && c.Nivel > t.Nivel && c.Nivel < len(nomesNivel) {
					t.Nivel, t.NomeNivel, t.Admin = c.Nivel, nomesNivel[c.Nivel], true
				}
			}
		case GrupoEspecial:
			for i := range j.Especiais {
				e := &j.Especiais[i]
				if e.ID != id {
					continue
				}
				if !e.Obtida {
					e.Obtida, e.Admin, e.Vezes = true, true, 1
				} else {
					e.Vezes = max(e.Vezes, 1) + 1
				}
			}
		}
	}
	sort.SliceStable(j.Condecoracoes, func(a, b int) bool { return j.Condecoracoes[a].Quando.After(j.Condecoracoes[b].Quando) })
}

// aplicarConquistasConcedidas marca as conquistas dadas pelo admin (roda
// depois de calcularConquistas, que recria a lista).
func aplicarConquistasConcedidas(j *Jogador, lista []Concedida) {
	for _, c := range lista {
		id, ok := strings.CutPrefix(c.Medalha, GrupoConquista+":")
		if !ok {
			continue
		}
		for i := range j.Conquistas {
			if q := &j.Conquistas[i]; q.ID == id && !q.Obtida {
				q.Obtida, q.Admin = true, true
				j.TotalConquistas++
			}
		}
	}
}

// calcularAparencia monta o visual do nome: automático pelas condecorações e,
// por cima, o que o admin personalizou.
func calcularAparencia(j *Jogador, v Visual) {
	a := Aparencia{Emojis: []string{}}
	forca := 0
	for _, c := range j.Condecoracoes { // a mais recente primeiro: empate fica com a última ganha
		if f := forcaRaridade[c.Raridade]; f > forca {
			forca, a.Raridade = f, c.Raridade
		}
	}
	if visual, ok := aparenciaRaridade[a.Raridade]; ok {
		a.Cor, a.Efeito = visual[0], visual[1]
	} else {
		// sombria comum ou zoeira: a cor vem da mais alta que pinta o nome
		f := 0
		for _, c := range j.Condecoracoes {
			if visual, ok := aparenciaRaridade[c.Raridade]; ok && forcaRaridade[c.Raridade] > f {
				f, a.Cor, a.Efeito = forcaRaridade[c.Raridade], visual[0], visual[1]
			}
		}
	}
	ordem := append([]Condecoracao(nil), j.Condecoracoes...)
	sort.SliceStable(ordem, func(x, y int) bool { return forcaRaridade[ordem[x].Raridade] > forcaRaridade[ordem[y].Raridade] })
	for _, c := range ordem {
		if len(a.Emojis) < MaxEmojis && !contemTexto(a.Emojis, c.Icone) {
			a.Emojis = append(a.Emojis, c.Icone)
		}
	}
	if v.Cor != "" {
		a.Cor, a.Personalizada = v.Cor, true
	}
	if v.Efeito != "" {
		a.Efeito, a.Personalizada = v.Efeito, true
		if v.Efeito == "nenhum" {
			a.Efeito = ""
		}
	}
	if len(v.Emojis) > 0 {
		a.Emojis, a.Personalizada = append([]string(nil), v.Emojis...), true
	}
	if v.Titulo != "" {
		a.Titulo, a.Personalizada = v.Titulo, true
	}
	j.Aparencia = a
}

// calcularCaminho soma os pontos de cada lado e dá um título.
func calcularCaminho(j *Jogador) {
	c := Caminho{Posicao: 50}
	for _, x := range j.Condecoracoes {
		peso := x.Pontos
		if peso == 0 {
			peso = 5 // zoeira conta um pouquinho para o lado, mas não dá pontos
		}
		if x.Lado == LadoSombrio {
			c.Sombrio += peso
		} else {
			c.Heroico += peso
		}
	}
	if total := c.Heroico + c.Sombrio; total > 0 {
		c.Posicao = (c.Sombrio*100 + total/2) / total
		switch {
		case c.Posicao <= caminhoHeroico:
			c.Titulo = "Paladino"
		case c.Posicao >= caminhoSombrio:
			c.Titulo = "Lenda Sombria"
		default:
			c.Titulo = "Anti-herói"
		}
	}
	j.Caminho = c
}

// acontecimentoDaConcedida vira uma linha na linha do tempo.
func acontecimentoDaConcedida(nome string, item ItemCatalogo, c Concedida) Acontecimento {
	medalha := item.Nome
	if item.Grupo == GrupoTrilha && c.Nivel > 0 && c.Nivel < len(nomesNivel) {
		medalha += " " + nomesNivel[c.Nivel]
	}
	texto := fmt.Sprintf("%s recebeu %s", nome, medalha)
	if raridadePedeMotivo(item.Raridade) {
		texto = fmt.Sprintf("%s recebeu a condecoração máxima: %s", nome, medalha)
	}
	if c.Motivo != "" {
		texto += " — “" + c.Motivo + "”"
	}
	return Acontecimento{Quando: c.Quando, Icone: item.Icone, Texto: texto, Jogador: nome}
}

package ranking

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// EventoJogo é uma linha do pzapi_eventos.log, gravado pelo mod PZ API Ponte
// (pasta mod/ deste repositório). "morte_srv" é a morte vista pelo próprio
// servidor (contagem oficial); "morte" é o mesmo abate visto pelo jogo do
// jogador, com detalhes (distância, noite, vida...).
type EventoJogo struct {
	T           int64   `json:"t"` // milissegundos (hora real)
	Jogador     string  `json:"jogador"`
	Tipo        string  `json:"tipo"`
	Alvo        string  `json:"alvo,omitempty"` // zumbi, npc, jogador
	Corredor    bool    `json:"corredor,omitempty"`
	Fogo        bool    `json:"fogo,omitempty"`
	Furtivo     bool    `json:"furtivo,omitempty"`
	Carro       bool    `json:"carro,omitempty"`
	NoCarro     bool    `json:"no_carro,omitempty"`
	Noite       bool    `json:"noite,omitempty"`
	Luz         bool    `json:"luz,omitempty"`
	Arma        string  `json:"arma,omitempty"`
	Dist        float64 `json:"dist,omitempty"`
	Vida        float64 `json:"vida,omitempty"`
	Perto       int     `json:"perto,omitempty"`
	Perseguindo int     `json:"perseguindo,omitempty"`
	Vitima      string  `json:"vitima,omitempty"`
	MesmaFaccao bool    `json:"mesma_faccao,omitempty"`
	Paciente    string  `json:"paciente,omitempty"`
	Por         string  `json:"por,omitempty"`
	Salvou      string  `json:"salvou,omitempty"` // morte_srv: o NPC morto mirava este jogador
}

// Quando devolve a hora do evento.
func (e EventoJogo) Quando() time.Time { return time.UnixMilli(e.T).UTC() }

// FotoResumo são os contadores da última foto do personagem que o ranking usa
// (o resto da ficha vai direto para a aba Personagem, só para o dono).
type FotoResumo struct {
	RecebidaEm      int64
	GuardouBase     int
	MetrosComAmigos int
}

// Abates contam as mortes da temporada pela contagem do servidor.
type Abates struct {
	Zumbis      int `json:"zumbis"`
	Corredores  int `json:"corredores"`
	NPCs        int `json:"npcs"`
	Jogadores   int `json:"jogadores"`
	CorpoACorpo int `json:"corpo_a_corpo"` // zumbis e NPCs sem arma de fogo e sem carro
	Fogo        int `json:"fogo"`
	Atropelados int `json:"atropelados"`
}

// Pontos por abate (corpo a corpo vale mais que arma de fogo ou carro).
const (
	pontosZumbiCorpo    = 0.2
	pontosZumbiOutro    = 0.1
	pontosCorredor      = 0.3 // extra
	pontosNPCCorpo      = 4.0
	pontosNPCOutro      = 3.0
	porAutomatico       = "automático"
	pistaDistanciaLonga = 25.0
)

// contarAbates soma os abates de cada jogador (sem diferenciar maiúsculas).
func contarAbates(eventos []EventoJogo) map[string]*Abates {
	por := map[string]*Abates{}
	pegar := func(nome string) *Abates {
		k := strings.ToLower(nome)
		if por[k] == nil {
			por[k] = &Abates{}
		}
		return por[k]
	}
	for _, e := range eventos {
		switch {
		case e.Tipo == "morte_srv":
			a := pegar(e.Jogador)
			if e.Alvo == "npc" {
				a.NPCs++
			} else {
				a.Zumbis++
				if e.Corredor {
					a.Corredores++
				}
			}
			switch {
			case e.Carro:
				a.Atropelados++
			case e.Fogo:
				a.Fogo++
			default:
				a.CorpoACorpo++
			}
		case e.Tipo == "morte" && e.Alvo == "jogador":
			pegar(e.Jogador).Jogadores++
		}
	}
	return por
}

// pontosDeAbates aplica os pesos de cada tipo de abate.
func pontosDeAbates(eventos []EventoJogo, nome string) float64 {
	soma := 0.0
	for _, e := range eventos {
		if e.Tipo != "morte_srv" || !strings.EqualFold(e.Jogador, nome) {
			continue
		}
		corpo := !e.Fogo && !e.Carro
		if e.Alvo == "npc" {
			if corpo {
				soma += pontosNPCCorpo
			} else {
				soma += pontosNPCOutro
			}
			continue
		}
		if corpo {
			soma += pontosZumbiCorpo
		} else {
			soma += pontosZumbiOutro
		}
		if e.Corredor {
			soma += pontosCorredor
		}
	}
	return soma
}

// regraAutomatica descreve, para o catálogo, como cada condecoração é ganha
// sozinha. As que não estão aqui continuam só pelo admin.
var regraAutomatica = map[string]string{
	"heroico:olho-de-aguia":     "Matar um zumbi ou NPC com arma de fogo a 25+ tiles",
	"heroico:anjo-da-guarda":    "Fazer curativo, desinfetar ou tratar outro jogador",
	"heroico:provedor":          "Guardar 30+ itens de comida, remédio ou munição na base do grupo",
	"heroico:mao-na-graxa":      "Consertar ou instalar 5 peças de veículo no mesmo dia",
	"heroico:heroi":             "Matar um NPC que estava mirando ou atacando um amigo",
	"heroico:muralha":           "Matar 10+ NPCs ou 40+ zumbis em 1 hora",
	"heroico:piloto-de-fuga":    "Dirigir 500 m com 2+ amigos no carro",
	"heroico:honra":             "Juntar 3 condecorações épicas heroicas na temporada",
	"heroico:fogo-amigo":        "Acertar alguém da sua facção",
	"heroico:barbeiro":          "Destruir o motor do carro que você dirigia",
	"heroico:isca-de-zumbi":     "Ter 30+ zumbis atrás de você ao mesmo tempo",
	"sombrio:ceifador":          "Matar outro jogador, ou 3 NPCs em 30 minutos",
	"sombrio:banho-de-sangue":   "Matar 5+ NPCs em 10 minutos",
	"sombrio:roleta-russa":      "Matar com 15+ zumbis atrás de você",
	"sombrio:cacador-noturno":   "Matar um NPC ou jogador de noite, sem lanterna",
	"sombrio:emboscador":        "Matar um NPC ou jogador agachado (furtivo)",
	"sombrio:adrenalina":        "Matar com menos de 20% de vida",
	"sombrio:kamikaze":          "10+ mortes corpo a corpo em 1 minuto",
	"sombrio:marca-do-ceifador": "Juntar 3 condecorações épicas sombrias na temporada",
	"sombrio:traidor":           "Matar alguém da própria facção",
	"sombrio:alvo-ambulante":    "Ser morto por NPCs ou jogadores 3 vezes na temporada",
}

// Limites das regras automáticas.
const (
	janelaMuralha       = time.Hour
	muralhaNPCs         = 10
	muralhaZumbis       = 40
	janelaBanho         = 10 * time.Minute
	banhoNPCs           = 5
	janelaCeifador      = 30 * time.Minute
	ceifadorNPCs        = 3
	janelaKamikaze      = time.Minute
	kamikazeMortes      = 10
	consertosPorDia     = 5
	roletaPerseguindo   = 15
	adrenalinaVida      = 20
	provedorItens       = 30
	pilotoMetros        = 500
	alvoAmbulanteMortes = 3
	epicasParaLendaria  = 3
)

// automaticas transforma os eventos do jogo (já da temporada) em
// condecorações, no máximo 1 de cada por jogador por dia (horário de
// Brasília), como se o admin tivesse dado.
func automaticas(eventos []EventoJogo, fotos map[string]FotoResumo) []Concedida {
	ordem := append([]EventoJogo(nil), eventos...)
	sort.SliceStable(ordem, func(a, b int) bool { return ordem[a].T < ordem[b].T })

	var saida []Concedida
	jaDada := map[string]bool{}
	dar := func(jogador, medalha string, quando time.Time, motivo string) {
		dia := quando.In(fusoJogadores).Format(time.DateOnly)
		chave := strings.ToLower(jogador) + "|" + medalha + "|" + dia
		if jaDada[chave] {
			return
		}
		jaDada[chave] = true
		saida = append(saida, Concedida{Jogador: jogador, Medalha: medalha, Motivo: motivo, Por: porAutomatico, Quando: quando})
	}

	// janelas: últimos abates de cada tipo por jogador, para "N em X minutos".
	janelas := map[string][]time.Time{}
	naJanela := func(chave string, t time.Time, janela time.Duration) int {
		lista := append(janelas[chave], t)
		inicio := 0
		for inicio < len(lista) && t.Sub(lista[inicio]) > janela {
			inicio++
		}
		janelas[chave] = lista[inicio:]
		return len(janelas[chave])
	}
	consertos := map[string]int{}
	mortoPorInimigo := map[string]int{}

	for _, e := range ordem {
		q := e.Quando()
		nome := e.Jogador
		k := strings.ToLower(nome)
		inimigo := e.Alvo == "npc" || e.Alvo == "jogador"
		switch e.Tipo {
		case "morte":
			if e.Fogo && e.Dist >= pistaDistanciaLonga && e.Alvo != "jogador" {
				dar(nome, "heroico:olho-de-aguia", q, fmt.Sprintf("tiro a %.0f tiles", e.Dist))
			}
			if e.Alvo == "jogador" {
				if e.MesmaFaccao {
					dar(nome, "sombrio:traidor", q, "matou "+e.Vitima+", da própria facção")
				} else {
					dar(nome, "sombrio:ceifador", q, "derrubou "+e.Vitima)
				}
			}
			if e.Perseguindo >= roletaPerseguindo {
				dar(nome, "sombrio:roleta-russa", q, fmt.Sprintf("%d zumbis atrás", e.Perseguindo))
			}
			if inimigo && e.Noite && !e.Luz {
				dar(nome, "sombrio:cacador-noturno", q, "")
			}
			if inimigo && e.Furtivo {
				dar(nome, "sombrio:emboscador", q, "")
			}
			if e.Vida > 0 && e.Vida < adrenalinaVida {
				dar(nome, "sombrio:adrenalina", q, fmt.Sprintf("com %.0f%% de vida", e.Vida))
			}
		case "morte_srv":
			if e.Alvo == "npc" {
				if naJanela(k+"|npc1h", q, janelaMuralha) >= muralhaNPCs {
					dar(nome, "heroico:muralha", q, "10 NPCs em 1 hora")
				}
				if naJanela(k+"|npc10m", q, janelaBanho) >= banhoNPCs {
					dar(nome, "sombrio:banho-de-sangue", q, "5 NPCs em 10 minutos")
				}
				if naJanela(k+"|npc30m", q, janelaCeifador) >= ceifadorNPCs {
					dar(nome, "sombrio:ceifador", q, "3 NPCs em 30 minutos")
				}
				if e.Salvou != "" && !strings.EqualFold(e.Salvou, nome) {
					dar(nome, "heroico:heroi", q, "salvou "+e.Salvou+" de um NPC")
				}
			} else if naJanela(k+"|zumbi1h", q, janelaMuralha) >= muralhaZumbis {
				dar(nome, "heroico:muralha", q, "40 zumbis em 1 hora")
			}
			if !e.Fogo && !e.Carro && naJanela(k+"|corpo1m", q, janelaKamikaze) >= kamikazeMortes {
				dar(nome, "sombrio:kamikaze", q, "10 mortes corpo a corpo em 1 minuto")
			}
		case "tratou":
			dar(nome, "heroico:anjo-da-guarda", q, "tratou "+e.Paciente)
		case "conserto":
			dia := k + "|" + q.In(fusoJogadores).Format(time.DateOnly)
			consertos[dia]++
			if consertos[dia] >= consertosPorDia {
				dar(nome, "heroico:mao-na-graxa", q, "5 peças no mesmo dia")
			}
		case "acerto_jogador":
			if e.MesmaFaccao {
				dar(nome, "heroico:fogo-amigo", q, "acertou "+e.Vitima)
			}
		case "carro_destruido":
			dar(nome, "heroico:barbeiro", q, "")
		case "isca":
			dar(nome, "heroico:isca-de-zumbi", q, fmt.Sprintf("%d zumbis atrás", e.Perseguindo))
		case "morreu":
			if e.Por == "jogador" || e.Por == "npc" {
				mortoPorInimigo[k]++
				if mortoPorInimigo[k] == alvoAmbulanteMortes {
					dar(nome, "sombrio:alvo-ambulante", q, "morto por NPCs ou jogadores 3 vezes")
				}
			}
		}
	}

	nomes := make([]string, 0, len(fotos))
	for nome := range fotos {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	for _, nome := range nomes {
		f := fotos[nome]
		q := time.UnixMilli(f.RecebidaEm).UTC()
		if f.GuardouBase >= provedorItens {
			dar(nome, "heroico:provedor", q, fmt.Sprintf("%d itens na base", f.GuardouBase))
		}
		if f.MetrosComAmigos >= pilotoMetros {
			dar(nome, "heroico:piloto-de-fuga", q, fmt.Sprintf("%d m com amigos no carro", f.MetrosComAmigos))
		}
	}
	return saida
}

// lendariasAutomaticas: quem juntou 3 épicas de um lado ganha a lendária
// daquele lado (uma vez por temporada).
func lendariasAutomaticas(concedidas []Concedida) []Concedida {
	ordem := append([]Concedida(nil), concedidas...)
	sort.SliceStable(ordem, func(a, b int) bool { return ordem[a].Quando.Before(ordem[b].Quando) })
	epicas := map[string]int{}
	tem := map[string]bool{}
	for _, c := range ordem {
		if c.Medalha == "heroico:honra" || c.Medalha == "sombrio:marca-do-ceifador" {
			tem[strings.ToLower(c.Jogador)+"|"+c.Medalha] = true
		}
	}
	var saida []Concedida
	for _, c := range ordem {
		item, ok := BuscarNoCatalogo(c.Medalha)
		if !ok || (item.Raridade != RaridadeEpica && item.Raridade != RaridadeSombriaEpica) {
			continue
		}
		lendaria := "heroico:honra"
		if item.Lado == LadoSombrio {
			lendaria = "sombrio:marca-do-ceifador"
		}
		k := strings.ToLower(c.Jogador) + "|" + lendaria
		epicas[k]++
		if epicas[k] == epicasParaLendaria && !tem[k] {
			tem[k] = true
			saida = append(saida, Concedida{Jogador: c.Jogador, Medalha: lendaria, Por: porAutomatico, Quando: c.Quando,
				Motivo: "3 condecorações épicas na temporada"})
		}
	}
	return saida
}

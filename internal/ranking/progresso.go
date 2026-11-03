package ranking

import (
	"fmt"
	"strings"
)

// Regras de pontuação. Ficam juntas aqui para ser fácil ajustar os pesos.
const (
	pontosPorHoraViva        = 1.0  // cada hora da vida atual
	pontosPorHoraMaiorVida   = 0.5  // cada hora da maior vida da temporada
	pontosPorNivel           = 5.0  // cada nível de habilidade (sem Condição Física e Força)
	pontosPorEspecialidade   = 20.0 // cada título de especialista
	pontosPorMorte           = -30.0
	nivelParaHabilidadeBoa   = 2 // "Polivalente" conta habilidades a partir deste nível
	nivelParaMestre          = 7
	nivelParaConquistaOficio = 3
)

// Parcela é uma linha da conta dos pontos ("12h vivo: +12").
type Parcela struct {
	Rotulo string  `json:"rotulo"`
	Pontos float64 `json:"pontos"`
}

// Requisito é uma condição para subir de patente.
type Requisito struct {
	Texto   string `json:"texto"`
	Feito   bool   `json:"feito"`
	Atual   int    `json:"atual"`
	Precisa int    `json:"precisa"`
}

// Patente é o "nível do sobrevivente".
type Patente struct {
	Nivel      int         `json:"nivel"`
	Nome       string      `json:"nome"`
	Icone      string      `json:"icone"`
	Requisitos []Requisito `json:"requisitos,omitempty"` // só na próxima patente: o que falta
}

// Conquista é uma medalha. Todas vêm na resposta: as não obtidas mostram o
// que fazer para ganhar.
type Conquista struct {
	ID        string `json:"id"`
	Nome      string `json:"nome"`
	Icone     string `json:"icone"`
	Descricao string `json:"descricao"`
	Obtida    bool   `json:"obtida"`
	Pontos    int    `json:"pontos,omitempty"` // só as especiais dão pontos
	Raridade  int    `json:"raridade"`         // % dos jogadores que têm
	Admin     bool   `json:"admin,omitempty"`  // concedida pelo admin (o jogo ainda não tinha registrado)
	Vezes     int    `json:"vezes,omitempty"`  // especial dada mais de uma vez pelo admin
}

// patente: pontos mínimos e um desafio extra. Quem tem os pontos mas não o
// desafio fica na patente de baixo, vendo o que falta.
type definicaoPatente struct {
	nome, icone string
	pontos      int
	desafio     func(j *Jogador) Requisito
}

var patentes = []definicaoPatente{
	{"Recém-chegado", "🌱", 0, nil},
	{"Sobrevivente", "🩹", 50, func(j *Jogador) Requisito { return req("Sobreviver 12h numa vida", j.MaiorVida, 12) }},
	{"Batedor", "🧭", 120, func(j *Jogador) Requisito { return req("Somar 10 níveis de habilidade", j.SomaNiveis, 10) }},
	{"Veterano", "🎖️", 250, func(j *Jogador) Requisito { return req("Uma vida de 72h (3 dias no jogo)", j.MaiorVida, 72) }},
	{"Lenda", "🏆", 450, func(j *Jogador) Requisito { return req("Ser especialista em 2 habilidades", len(j.Titulos), 2) }},
	{"Mito do apocalipse", "👑", 700, func(j *Jogador) Requisito { return req("Uma vida de 168h (7 dias no jogo)", j.MaiorVida, 168) }},
}

func req(texto string, atual, precisa int) Requisito {
	return Requisito{Texto: texto, Atual: atual, Precisa: precisa, Feito: atual >= precisa}
}

// calcularPontos preenche Pontos e Conta. O total nunca fica negativo.
func calcularPontos(j *Jogador) {
	j.Conta = []Parcela{}
	soma := 0.0
	somar := func(rotulo string, pontos float64) {
		if pontos == 0 {
			return
		}
		j.Conta = append(j.Conta, Parcela{Rotulo: rotulo, Pontos: pontos})
		soma += pontos
	}
	if j.Vivo {
		somar(fmt.Sprintf("%dh na vida atual", j.HorasVivo), float64(j.HorasVivo)*pontosPorHoraViva)
	}
	somar(fmt.Sprintf("maior vida: %dh", j.MaiorVida), float64(j.MaiorVida)*pontosPorHoraMaiorVida)
	somar(fmt.Sprintf("%d níveis de habilidade", j.SomaNiveis), float64(j.SomaNiveis)*pontosPorNivel)
	somar(fmt.Sprintf("%d título(s) de especialista", len(j.Titulos)), float64(len(j.Titulos))*pontosPorEspecialidade)
	somar(fmt.Sprintf("%d morte(s)", j.Mortes), float64(j.Mortes)*pontosPorMorte)

	medalhas, pontosMedalhas := 0, 0.0
	for _, t := range j.Trilhas {
		if t.Nivel > 0 {
			medalhas++
			pontosMedalhas += pontosNivel[t.Nivel]
		}
	}
	somar(fmt.Sprintf("%d medalha(s) de trilha", medalhas), pontosMedalhas)
	especiais, pontosEspeciais := 0, 0.0
	for _, c := range j.Especiais {
		if c.Obtida && c.Pontos > 0 {
			vezes := max(c.Vezes, 1)
			especiais += vezes
			pontosEspeciais += float64(c.Pontos * vezes)
		}
	}
	somar(fmt.Sprintf("%d medalha(s) especial(is)", especiais), pontosEspeciais)
	somar(fmt.Sprintf("%d cidade(s) visitada(s)", len(j.Cidades)), float64(len(j.Cidades))*pontosPorCidade)
	somar(fmt.Sprintf("%d desafio(s) da semana", j.DesafiosCumpridos), float64(j.DesafiosCumpridos)*pontosPorDesafio)
	if j.Abates != nil {
		total := j.Abates.Zumbis + j.Abates.NPCs
		somar(fmt.Sprintf("%d abate(s) (zumbis e NPCs)", total), j.pontosAbates)
	}
	pontosCondecoracoes := 0
	for _, c := range j.Condecoracoes {
		pontosCondecoracoes += c.Pontos
	}
	somar(fmt.Sprintf("%d condecoração(ões)", len(j.Condecoracoes)), float64(pontosCondecoracoes))
	if soma < 0 {
		soma = 0
	}
	j.Pontos = int(soma + 0.5)
}

// calcularPatente põe a patente atual e, se houver, a próxima com o que falta.
func calcularPatente(j *Jogador) {
	atual := 0
	for i := 1; i < len(patentes); i++ {
		p := patentes[i]
		if j.Pontos < p.pontos || !p.desafio(j).Feito {
			break
		}
		atual = i
	}
	j.Patente = Patente{Nivel: atual + 1, Nome: patentes[atual].nome, Icone: patentes[atual].icone}
	if atual+1 < len(patentes) {
		p := patentes[atual+1]
		j.Proxima = &Patente{
			Nivel: atual + 2, Nome: p.nome, Icone: p.icone,
			Requisitos: []Requisito{req(fmt.Sprintf("%d pontos", p.pontos), j.Pontos, p.pontos), p.desafio(j)},
		}
	}
}

type definicaoConquista struct {
	id, nome, icone, descricao string
	obtida                     func(j *Jogador) bool
}

func nivel(j *Jogador, hab string) int { return j.habilidades[hab] }

var conquistas = []definicaoConquista{
	{"primeiros-passos", "Primeiros passos", "👣", "Entrar no mundo nesta temporada", func(j *Jogador) bool { return true }},
	{"um-dia", "Um dia de cada vez", "🌅", "Sobreviver 24h numa vida", func(j *Jogador) bool { return j.MaiorVida >= 24 }},
	{"tres-dias", "Resistente", "⛺", "Sobreviver 72h numa vida", func(j *Jogador) bool { return j.MaiorVida >= 72 }},
	{"semana", "Uma semana viva", "📅", "Sobreviver 168h numa vida", func(j *Jogador) bool { return j.MaiorVida >= 168 }},
	{"intocavel", "Intocável", "🛡️", "Chegar a 48h sem morrer nenhuma vez na temporada", func(j *Jogador) bool { return j.Mortes == 0 && j.MaiorVida >= 48 }},
	{"fenix", "Fênix", "🔥", "Morrer e voltar para o mundo", func(j *Jogador) bool { return j.Mortes > 0 && j.Vivo }},
	{"aprendiz", "Aprendiz", "📚", "Somar 10 níveis de habilidade", func(j *Jogador) bool { return j.SomaNiveis >= 10 }},
	{"polivalente", "Polivalente", "🧰", "Ter 5 habilidades no nível 2 ou mais", func(j *Jogador) bool { return contarHabilidades(j, nivelParaHabilidadeBoa) >= 5 }},
	{"mestre", "Mestre", "🎓", "Chegar ao nível 7 numa habilidade", func(j *Jogador) bool { return contarHabilidades(j, nivelParaMestre) >= 1 }},
	{"especialista", "O melhor do grupo", "🎖️", "Ser especialista numa habilidade", func(j *Jogador) bool { return len(j.Titulos) >= 1 }},
	{"carpinteiro", "Mãos à obra", "🔨", "Carpintaria nível 3", func(j *Jogador) bool { return nivel(j, "Woodwork") >= nivelParaConquistaOficio }},
	{"medico", "Doutor", "🩺", "Primeiros socorros nível 3", func(j *Jogador) bool { return nivel(j, "Doctor") >= nivelParaConquistaOficio }},
	{"mecanico", "Mecânico", "🔧", "Mecânica nível 3", func(j *Jogador) bool { return nivel(j, "Mechanics") >= nivelParaConquistaOficio }},
	{"chef", "Chef", "🍳", "Culinária nível 3", func(j *Jogador) bool { return nivel(j, "Cooking") >= nivelParaConquistaOficio }},
	{"atirador", "Atirador", "🎯", "Pontaria nível 3", func(j *Jogador) bool { return nivel(j, "Aiming") >= nivelParaConquistaOficio }},
	{"atleta", "Atleta", "🏃", "Condição Física nível 7", func(j *Jogador) bool { return nivel(j, "Fitness") >= 7 }},
}

// contarHabilidades conta as habilidades no nível minimo ou acima (sem
// Condição Física e Força, que começam em 5).
func contarHabilidades(j *Jogador, minimo int) int {
	n := 0
	for hab, v := range j.habilidades {
		if _, inicial := nivelInicial[hab]; !inicial && v >= minimo {
			n++
		}
	}
	return n
}

func calcularConquistas(j *Jogador) {
	j.Conquistas = make([]Conquista, 0, len(conquistas))
	j.TotalConquistas = 0
	for _, c := range conquistas {
		ok := c.obtida(j)
		if ok {
			j.TotalConquistas++
		}
		j.Conquistas = append(j.Conquistas, Conquista{ID: c.id, Nome: c.nome, Icone: c.icone, Descricao: c.descricao, Obtida: ok})
	}
}

// somaSemIniciais soma os níveis sem Condição Física e Força.
func somaSemIniciais(h map[string]int) int {
	s := 0
	for k, v := range h {
		if _, inicial := nivelInicial[k]; !inicial {
			s += v
		}
	}
	return s
}

// listaPatentes devolve todas as patentes com o que cada uma exige, para a
// tela "como funciona".
func listaPatentes() []Patente {
	vazio := &Jogador{habilidades: map[string]int{}}
	lista := make([]Patente, 0, len(patentes))
	for i, p := range patentes {
		pt := Patente{Nivel: i + 1, Nome: p.nome, Icone: p.icone, Requisitos: []Requisito{}}
		if p.desafio != nil {
			d := p.desafio(vazio)
			pt.Requisitos = append(pt.Requisitos,
				Requisito{Texto: fmt.Sprintf("%d pontos", p.pontos), Precisa: p.pontos},
				Requisito{Texto: d.Texto, Precisa: d.Precisa})
		}
		lista = append(lista, pt)
	}
	return lista
}

// regrasDePontos explica a pontuação em frases curtas, a partir das mesmas
// constantes usadas no cálculo (não tem como a tela e a conta divergirem).
func regrasDePontos() []string {
	n := func(v float64) string { return strings.Replace(fmt.Sprintf("%+g", v), ".", ",", 1) }
	return []string{
		n(pontosPorHoraViva) + " por hora da vida atual",
		n(pontosPorHoraMaiorVida) + " por hora da maior vida da temporada",
		n(pontosPorNivel) + " por nível de habilidade (sem Condição Física e Força)",
		fmt.Sprintf("%s por título de especialista (o melhor do grupo, nível %d ou mais)", n(pontosPorEspecialidade), nivelMinimoEspecialista),
		n(pontosPorMorte) + " por morte",
		fmt.Sprintf("Medalhas de trilha: %s bronze, %s prata, %s ouro, %s diamante (só a mais alta de cada trilha)",
			n(pontosNivel[1]), n(pontosNivel[2]), n(pontosNivel[3]), n(pontosNivel[4])),
		"Medalhas especiais: " + faixaDePontos(func(it ItemCatalogo) bool { return it.Grupo == GrupoEspecial }) + ", conforme a medalha (as engraçadas não valem pontos)",
		n(pontosPorCidade) + " por cidade visitada",
		n(pontosPorDesafio) + " por desafio da semana cumprido",
		fmt.Sprintf("Abates (com o mod PZ API Ponte, contados pelo servidor): zumbi %s no corpo a corpo e %s com arma de fogo ou carro, %s a mais se for corredor; NPC %s no corpo a corpo e %s de outro jeito",
			n(pontosZumbiCorpo), n(pontosZumbiOutro), n(pontosCorredor), n(pontosNPCCorpo), n(pontosNPCOutro)),
		fmt.Sprintf("Condecorações do admin (heroicas e sombrias), cada uma com o seu valor: comum %s, rara %s, épica %s, lendárias (Medalha de Honra e Marca do Ceifador) %s; zoeira não vale pontos",
			faixaDeRaridade(RaridadeComum, RaridadeSombria), faixaDeRaridade(RaridadeRara, RaridadeSombriaRara),
			faixaDeRaridade(RaridadeEpica, RaridadeSombriaEpica), faixaDeRaridade(RaridadeLendaria, RaridadeLendariaSombria)),
		"O total nunca fica abaixo de zero",
	}
}

// faixaDePontos devolve "+10 a +80" com o menor e o maior valor (acima de
// zero) das medalhas do catálogo que passam no filtro.
func faixaDePontos(filtro func(ItemCatalogo) bool) string {
	menor, maior := 0, 0
	for _, it := range Catalogo() {
		if !filtro(it) || it.Pontos <= 0 {
			continue
		}
		if menor == 0 || it.Pontos < menor {
			menor = it.Pontos
		}
		maior = max(maior, it.Pontos)
	}
	if menor == maior {
		return fmt.Sprintf("+%d", maior)
	}
	return fmt.Sprintf("+%d a +%d", menor, maior)
}

func faixaDeRaridade(raridades ...string) string {
	return faixaDePontos(func(it ItemCatalogo) bool { return contemTexto(raridades, it.Raridade) })
}

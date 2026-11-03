package ranking

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Ranking é a resposta de GET /ranking.
type Ranking struct {
	Desde         *time.Time      `json:"desde,omitempty"` // início da temporada; nil = desde sempre
	Jogadores     []Jogador       `json:"jogadores"`
	Especialistas []Especialista  `json:"especialistas"`
	Mortes        []Morte         `json:"mortes"` // mural, da mais recente para a mais antiga (até 10)
	DiasSemMortes int             `json:"dias_sem_mortes"`
	Destaque      *Destaque       `json:"destaque_semana,omitempty"` // quem mais subiu níveis nos últimos 7 dias
	Patentes      []Patente       `json:"patentes"`                  // todas, com o que cada uma exige
	Regras        []string        `json:"regras"`                    // como os pontos são contados
	Desafio       *Desafio        `json:"desafio,omitempty"`         // meta da semana (desafio.go)
	Recordes      []Recorde       `json:"recordes"`                  // historia.go
	LinhaDoTempo  []Acontecimento `json:"linha_do_tempo"`            // mais recentes primeiro
	HallDaFama    []Podio         `json:"hall_da_fama"`              // temporadas encerradas
	Destaques     []Acontecimento `json:"destaques"`                 // condecorações épicas e lendárias das últimas 24 h
	Catalogo      []ItemCatalogo  `json:"catalogo"`                  // todas as medalhas (catalogo.go)
	TemMod        bool            `json:"tem_mod,omitempty"`         // há dados do mod PZ API Ponte
	TemPresenca   bool            `json:"tem_presenca"`              // há log de entradas e saídas (medalhas de tempo online)
	CalculadoEm   time.Time       `json:"calculado_em"`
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

	// Medalhas (medalhas.go) e ficha (historia.go).
	Trilhas           []Trilha          `json:"trilhas"`
	Especiais         []Conquista       `json:"especiais"`
	Condecoracoes     []Condecoracao    `json:"condecoracoes"` // heroicas e sombrias, a mais recente primeiro
	Aparencia         Aparencia         `json:"aparencia"`     // cor, efeito, emojis e título do nome
	Caminho           Caminho           `json:"caminho"`
	Abates            *Abates           `json:"abates,omitempty"` // só com o mod PZ API Ponte
	Cidades           []string          `json:"cidades"`          // na ordem da primeira visita
	HorasOnline       float64           `json:"horas_online"`
	MaiorSessaoMin    int               `json:"maior_sessao_min"`
	DiasSeguidos      int               `json:"dias_seguidos"`
	Vidas             []Vida            `json:"vidas"` // as mais recentes primeiro (até 10)
	Desafio           *ProgressoDesafio `json:"desafio,omitempty"`
	DesafiosCumpridos int               `json:"desafios_cumpridos"`

	habilidades map[string]int
	baseSemana  int  // soma de níveis no começo da janela de 7 dias
	temBase     bool // baseSemana já foi definida

	vidaAtual     *Vida
	todasVidas    []Vida
	morreuCedo    bool
	morreuLonge   bool
	coruja        bool
	esquadraoMin  int
	sozinhoMin    int
	melhorPosicao int // melhor colocação numa temporada encerrada (0 = nunca no pódio)
	pontosAbates  float64
	niveisPorDia  map[string]int
}

// Vida é uma vida do personagem: do começo (ou do início da temporada) até a morte.
type Vida struct {
	Numero       int        `json:"numero"`
	Inicio       time.Time  `json:"inicio"`
	Fim          *time.Time `json:"fim,omitempty"`
	Horas        int        `json:"horas"`
	CidadeInicio string     `json:"cidade_inicio,omitempty"`
	CidadeMorte  string     `json:"cidade_morte,omitempty"`
	Viva         bool       `json:"viva"`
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
	Cidade  string    `json:"cidade,omitempty"`
}

// Condição Física e Força começam em 5 para todo mundo: só contam para
// especialista acima disso, e ficam fora da soma de níveis.
var nivelInicial = map[string]int{"Fitness": 5, "Strength": 5}

const maxMortesNoMural = 10

// Especialista só a partir do nível 3: nível 1 ou 2 quase todo mundo tem
// pela profissão, e daria título de graça.
const nivelMinimoEspecialista = 3

// Montar junta as linhas do PerkLog (em ordem cronológica) num ranking, sem
// presença nem extras. desde é o início da temporada (zero = sem temporada)
// e agora, o momento do cálculo.
func Montar(linhas []Linha, desde, agora time.Time) Ranking {
	return MontarCompleto(linhas, nil, Extras{}, desde, agora)
}

// MontarCompleto é o Montar com as sessões (log de entradas e saídas) e os
// extras do banco (medalhas dadas pelo admin, visuais e pódios).
func MontarCompleto(linhas []Linha, sessoes []Sessao, extras Extras, desde, agora time.Time) Ranking {
	por := map[string]*Jogador{}
	var mortes []Morte
	var linha []Acontecimento
	semanas := map[int64]map[string]*semana{}
	pegarSemana := func(t time.Time, nome string) *semana {
		k := inicioDaSemana(t).Unix()
		if semanas[k] == nil {
			semanas[k] = map[string]*semana{}
		}
		s := semanas[k][nome]
		if s == nil {
			s = &semana{niveis: map[string]int{}}
			semanas[k][nome] = s
		}
		return s
	}
	inicioSemana := agora.Add(-7 * 24 * time.Hour)
	for _, l := range linhas {
		j := por[l.Jogador]
		if j == nil {
			j = &Jogador{Nome: l.Jogador, habilidades: map[string]int{}, Cidades: []string{}, niveisPorDia: map[string]int{}}
			por[l.Jogador] = j
		}
		if l.Quando.After(j.UltimaVez) {
			j.UltimaVez = l.Quando
		}
		j.HorasVivo = l.Horas
		if l.Horas > j.MaiorVida {
			j.MaiorVida = l.Horas
		}
		sem := pegarSemana(l.Quando, l.Jogador)
		if l.Horas > sem.maiorVida {
			sem.maiorVida = l.Horas
		}
		cidade := CidadeEm(l.X, l.Y)
		if j.vidaAtual == nil {
			j.vidaAtual = &Vida{Numero: len(j.todasVidas) + 1, Inicio: l.Quando}
		}
		j.vidaAtual.Horas = l.Horas
		if j.vidaAtual.CidadeInicio == "" {
			j.vidaAtual.CidadeInicio = cidade
		}
		if cidade != "" && !contem(j.Cidades, cidade) {
			if len(j.Cidades) > 0 {
				sem.cidadesNovas++
				linha = append(linha, Acontecimento{Quando: l.Quando, Jogador: l.Jogador, Icone: "🗺️", Texto: fmt.Sprintf("%s chegou a %s pela primeira vez", l.Jogador, cidade)})
			}
			j.Cidades = append(j.Cidades, cidade)
		}
		switch l.Tipo {
		case Morreu:
			j.Vivo = false
			j.Mortes++
			sem.mortes++
			mortes = append(mortes, Morte{Jogador: l.Jogador, Quando: l.Quando, Horas: l.Horas, Cidade: cidade})
			if l.Horas < horasPrimeiroDiaRuim {
				j.morreuCedo = true
			}
			v := j.vidaAtual
			v.CidadeMorte = cidade
			if cidade != "" && v.CidadeInicio != "" && cidade != v.CidadeInicio {
				j.morreuLonge = true
			}
			fim := l.Quando
			v.Fim = &fim
			j.todasVidas = append(j.todasVidas, *v)
			j.vidaAtual = nil
			onde := ""
			if cidade != "" {
				onde = " em " + cidade
			}
			linha = append(linha, Acontecimento{Quando: l.Quando, Jogador: l.Jogador, Icone: "🪦", Texto: fmt.Sprintf("%s morreu%s depois de %dh de vida", l.Jogador, onde, l.Horas)})
		case Habilidades, SubiuNivel:
			j.Vivo = true
			if l.Tipo == SubiuNivel {
				for hab, n := range l.Habilidades {
					sem.niveis[hab]++
					j.niveisPorDia[l.Quando.In(fusoJogadores).Format(time.DateOnly)]++
					if n >= nivelParaLinhaDoTempo {
						linha = append(linha, Acontecimento{Quando: l.Quando, Jogador: l.Jogador, Icone: "📈", Texto: fmt.Sprintf("%s chegou ao nível %d em %s", l.Jogador, n, rotulo(hab))})
					}
				}
			}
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

	r := Ranking{Jogadores: []Jogador{}, Especialistas: []Especialista{}, Mortes: []Morte{}, Patentes: listaPatentes(), Regras: regrasDePontos(),
		Recordes: []Recorde{}, LinhaDoTempo: []Acontecimento{}, HallDaFama: []Podio{}, Destaques: []Acontecimento{}, Catalogo: Catalogo(), CalculadoEm: agora}
	if !desde.IsZero() {
		d := desde
		r.Desde = &d
	}
	lista := make([]*Jogador, 0, len(por))
	for _, j := range por {
		j.SomaNiveis = somaSemIniciais(j.habilidades)
		if ganho := j.SomaNiveis - j.baseSemana; ganho > 0 {
			j.NiveisSemana = ganho
		}
		j.Vidas = vidasRecentes(j)
		lista = append(lista, j)
	}

	// Presença (log de entradas e saídas), casando o nome sem diferenciar maiúsculas.
	// O mesmo jogador pode aparecer como "Ana" e "ana": tudo vira minúscula.
	sessoes = cortar(sessoes, desde, agora)
	for i := range sessoes {
		sessoes[i].Jogador = strings.ToLower(sessoes[i].Jogador)
	}
	r.TemPresenca = len(sessoes) > 0
	presencas := calcularPresencas(sessoes)
	for _, j := range lista {
		if p := presencas[strings.ToLower(j.Nome)]; p != nil {
			j.HorasOnline = float64(int(p.online.Hours()*10)) / 10
			j.MaiorSessaoMin = int(p.maiorSessao.Minutes())
			j.DiasSeguidos = p.diasSeguidos
			j.coruja = p.coruja
			j.esquadraoMin = int(p.esquadrao.Minutes())
			j.sozinhoMin = int(p.sozinho.Minutes())
		}
	}

	// Mod PZ API Ponte: abates da temporada (contagem do servidor) e as
	// condecorações automáticas, que entram junto com as do admin.
	var eventos []EventoJogo
	for _, e := range extras.Eventos {
		if desde.IsZero() || !e.Quando().Before(desde) {
			eventos = append(eventos, e)
		}
	}
	fotos := map[string]FotoResumo{}
	for nome, f := range extras.Fotos {
		if desde.IsZero() || !time.UnixMilli(f.RecebidaEm).Before(desde) {
			fotos[nome] = f
		}
	}
	r.TemMod = len(extras.Eventos) > 0 || len(extras.Fotos) > 0
	if r.TemMod {
		abates := contarAbates(eventos)
		for _, j := range lista {
			if a := abates[strings.ToLower(j.Nome)]; a != nil {
				j.Abates = a
			} else {
				j.Abates = &Abates{}
			}
			j.pontosAbates = pontosDeAbates(eventos, j.Nome)
		}
	}
	todas := append([]Concedida(nil), extras.Concedidas...)
	auto := automaticas(eventos, fotos)
	for i := range auto {
		auto[i].ID = -int64(i + 1) // negativas: não estão no banco (não dá para retirar)
	}
	todas = append(todas, auto...)
	var daTemporada []Concedida
	for _, c := range todas {
		if desde.IsZero() || !c.Quando.Before(desde) {
			daTemporada = append(daTemporada, c)
		}
	}
	lendarias := lendariasAutomaticas(daTemporada)
	for i := range lendarias {
		lendarias[i].ID = -int64(len(auto) + i + 1)
	}
	todas = append(todas, lendarias...)

	// Extras: medalhas dadas pelo admin (e as automáticas) nesta temporada e
	// pódios das encerradas.
	concedidas := map[*Jogador][]Concedida{}
	for _, c := range todas {
		if !desde.IsZero() && c.Quando.Before(desde) {
			continue
		}
		item, ok := BuscarNoCatalogo(c.Medalha)
		if !ok {
			continue // medalha que saiu do catálogo
		}
		for _, j := range lista {
			if !strings.EqualFold(j.Nome, c.Jogador) {
				continue
			}
			concedidas[j] = append(concedidas[j], c)
			linha = append(linha, acontecimentoDaConcedida(j.Nome, item, c))
			if (item.Grupo == GrupoHeroico || item.Grupo == GrupoSombrio) && forcaRaridade[item.Raridade] >= forcaRaridade[RaridadeEpica] && agora.Sub(c.Quando) < 24*time.Hour {
				r.Destaques = append(r.Destaques, acontecimentoDaConcedida(j.Nome, item, c))
			}
		}
	}
	for _, p := range extras.Podios {
		r.HallDaFama = append(r.HallDaFama, p)
		for pos, nome := range p.Jogadores {
			for _, j := range lista {
				if strings.EqualFold(j.Nome, nome) && (j.melhorPosicao == 0 || pos+1 < j.melhorPosicao) {
					j.melhorPosicao = pos + 1
				}
			}
		}
	}

	// Desafio da semana: conta as semanas cumpridas e mostra a atual. As
	// semanas em que alguém só ficou online (sem linha no PerkLog) também contam.
	for _, s := range sessoes {
		for w := inicioDaSemana(s.Inicio); w.Before(s.Fim); w = w.AddDate(0, 0, 7) {
			if semanas[w.Unix()] == nil {
				semanas[w.Unix()] = map[string]*semana{}
			}
		}
	}
	atual := inicioDaSemana(agora)
	r.Desafio = desafioPublico(atual)
	for k, porJogador := range semanas {
		inicio := time.Unix(k, 0).In(fusoJogadores)
		d := desafioDaSemana(inicio)
		for _, j := range lista {
			s := porJogador[j.Nome]
			if s == nil {
				s = &semana{niveis: map[string]int{}}
			}
			online := onlineEntre(sessoes, strings.ToLower(j.Nome), inicio, inicio.AddDate(0, 0, 7))
			if d.medir(s, online) >= d.meta {
				j.DesafiosCumpridos++
			}
		}
	}
	for _, j := range lista {
		s := semanas[atual.Unix()][j.Nome]
		if s == nil {
			s = &semana{niveis: map[string]int{}}
		}
		online := onlineEntre(sessoes, strings.ToLower(j.Nome), atual, atual.AddDate(0, 0, 7))
		v := desafioDaSemana(atual).medir(s, online)
		j.Desafio = &ProgressoDesafio{Atual: v, Meta: r.Desafio.Meta, Feito: v >= r.Desafio.Meta}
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
		calcularTrilhas(j)
		calcularEspeciais(j)
		aplicarConcedidas(j, concedidas[j])
		calcularPontos(j)
		calcularPatente(j)
		calcularConquistas(j)
		aplicarConquistasConcedidas(j, concedidas[j])
		calcularAparencia(j, extras.Visuais[strings.ToLower(j.Nome)])
		calcularCaminho(j)
	}
	calcularRaridades(lista)
	for _, j := range lista {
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
	r.Recordes = recordes(lista)
	r.LinhaDoTempo = ultimosAcontecimentos(linha)
	sort.SliceStable(r.Destaques, func(a, b int) bool { return r.Destaques[a].Quando.After(r.Destaques[b].Quando) })
	if len(r.Destaques) > maxDestaques {
		r.Destaques = r.Destaques[:maxDestaques]
	}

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

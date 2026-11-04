package ranking

import (
	"strings"
	"testing"
	"time"
)

func evJogo(t time.Time, jogador, tipo string, mudar func(e *EventoJogo)) EventoJogo {
	e := EventoJogo{T: t.UnixMilli(), Jogador: jogador, Tipo: tipo}
	if mudar != nil {
		mudar(&e)
	}
	return e
}

func TestAbatesEPontosDoMod(t *testing.T) {
	t0 := time.Date(2026, 11, 3, 18, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1), perk(t0, "Bia", naEstrada, "Login", 1))
	eventos := []EventoJogo{
		evJogo(t0, "ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "zumbi" }),                                   // corpo 0.2
		evJogo(t0, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "zumbi"; e.Fogo = true; e.Corredor = true }), // 0.1 + 0.3
		evJogo(t0, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "zumbi"; e.Carro = true }),                   // 0.1
		evJogo(t0, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" }),                                     // 4
		evJogo(t0, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "zumbi" }),                                       // detalhe: não conta de novo
		evJogo(t0.Add(-48*time.Hour), "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" }),                  // antes da temporada
	}
	r := MontarCompleto(linhas, nil, Extras{Eventos: eventos}, t0.Add(-time.Hour), t0.Add(time.Hour))
	if !r.TemMod {
		t.Fatal("tem_mod devia ser true")
	}
	ana, bia := achar(t, r, "Ana"), achar(t, r, "Bia")
	quero := Abates{Zumbis: 3, Corredores: 1, NPCs: 1, CorpoACorpo: 2, Fogo: 1, Atropelados: 1}
	if ana.Abates == nil || *ana.Abates != quero {
		t.Fatalf("abates da Ana = %+v, queria %+v", ana.Abates, quero)
	}
	if bia.Abates == nil || *bia.Abates != (Abates{}) {
		t.Errorf("Bia sem abates = %+v", bia.Abates)
	}
	tem := false
	for _, p := range ana.Conta {
		if strings.HasPrefix(p.Rotulo, "4 abate(s)") && p.Pontos > 4.69 && p.Pontos < 4.71 {
			tem = true
		}
	}
	if !tem {
		t.Errorf("conta sem os abates (4,7 pontos): %+v", ana.Conta)
	}
	achou := false
	for _, rec := range r.Recordes {
		if rec.Titulo == "Mais NPCs mortos" && rec.Jogadores[0] == "Ana" {
			achou = true
		}
	}
	if !achou {
		t.Errorf("recordes = %+v", r.Recordes)
	}
	// Sem o mod: nada de abates na resposta.
	if s := MontarCompleto(linhas, nil, Extras{}, time.Time{}, t0); s.TemMod || achar(t, s, "Ana").Abates != nil {
		t.Error("sem eventos do mod não devia ter abates")
	}
}

func TestCondecoracoesAutomaticas(t *testing.T) {
	t0 := time.Date(2026, 11, 3, 18, 0, 0, 0, time.UTC) // 15h em Brasília
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1), perk(t0, "Bia", naEstrada, "Login", 1))
	var eventos []EventoJogo
	add := func(dt time.Duration, jogador, tipo string, mudar func(e *EventoJogo)) {
		eventos = append(eventos, evJogo(t0.Add(dt), jogador, tipo, mudar))
	}
	add(0, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "zumbi"; e.Fogo = true; e.Dist = 31 })
	add(time.Minute, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "zumbi"; e.Fogo = true; e.Dist = 40 })  // mesmo dia: não repete
	add(25*time.Hour, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "zumbi"; e.Fogo = true; e.Dist = 26 }) // outro dia: repete
	add(0, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "npc"; e.Furtivo = true; e.Noite = true })
	add(0, "Ana", "morte", func(e *EventoJogo) { e.Alvo = "jogador"; e.Vitima = "bia"; e.Vida = 15 })
	add(0, "Bia", "tratou", func(e *EventoJogo) { e.Paciente = "ana" })
	add(0, "Bia", "acerto_jogador", func(e *EventoJogo) { e.Vitima = "ana"; e.MesmaFaccao = true })
	add(0, "Bia", "isca", func(e *EventoJogo) { e.Perseguindo = 33 })
	for i := 0; i < 5; i++ {
		add(time.Duration(i)*time.Minute, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" }) // 5 NPCs em 4 min
	}
	for i := 0; i < 10; i++ {
		add(2*time.Hour+time.Duration(i)*5*time.Second, "Bia", "morte_srv", func(e *EventoJogo) { e.Alvo = "zumbi" }) // 10 em 45 s
	}
	for i := 0; i < 3; i++ {
		add(time.Duration(i)*time.Hour, "Bia", "morreu", func(e *EventoJogo) { e.Por = "jogador" })
	}
	fotos := map[string]FotoResumo{"Bia": {RecebidaEm: t0.UnixMilli(), GuardouBase: 31, MetrosComAmigos: 120}}
	r := MontarCompleto(linhas, nil, Extras{Eventos: eventos, Fotos: fotos}, time.Time{}, t0.Add(30*time.Hour))
	contar := func(j Jogador) map[string]int {
		m := map[string]int{}
		for _, c := range j.Condecoracoes {
			m[strings.SplitN(c.Medalha, ":", 2)[1]]++
			if c.Por != "automático" || c.ID >= 0 {
				t.Errorf("automática com Por=%q ID=%d", c.Por, c.ID)
			}
		}
		return m
	}
	ana, bia := contar(achar(t, r, "Ana")), contar(achar(t, r, "Bia"))
	for medalha, n := range map[string]int{"olho-de-aguia": 2, "emboscador": 1, "cacador-noturno": 1, "ceifador": 1, "adrenalina": 1, "banho-de-sangue": 1} {
		if ana[medalha] != n {
			t.Errorf("Ana %s = %d, queria %d (todas: %v)", medalha, ana[medalha], n, ana)
		}
	}
	for medalha, n := range map[string]int{"anjo-da-guarda": 1, "fogo-amigo": 1, "isca-de-zumbi": 1, "kamikaze": 1, "alvo-ambulante": 1, "provedor": 1, "piloto-de-fuga": 0} {
		if bia[medalha] != n {
			t.Errorf("Bia %s = %d, queria %d (todas: %v)", medalha, bia[medalha], n, bia)
		}
	}
	if !strings.Contains(r.LinhaDoTempo[0].Texto, "recebeu") && len(r.LinhaDoTempo) == 0 {
		t.Error("as automáticas deviam ir para a linha do tempo")
	}
}

func TestLendariaAutomatica(t *testing.T) {
	t0 := time.Date(2026, 11, 3, 18, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1))
	extras := Extras{Concedidas: []Concedida{
		{ID: 1, Jogador: "Ana", Medalha: "heroico:libertador", Quando: t0},
		{ID: 2, Jogador: "Ana", Medalha: "heroico:lider-de-esquadrao", Quando: t0.Add(time.Minute)},
		{ID: 3, Jogador: "Ana", Medalha: "heroico:libertador", Quando: t0.Add(2 * time.Minute)},
	}}
	ana := achar(t, MontarCompleto(linhas, nil, extras, time.Time{}, t0.Add(time.Hour)), "Ana")
	honras := 0
	for _, c := range ana.Condecoracoes {
		if c.Medalha == "heroico:honra" {
			honras++
		}
	}
	if honras != 1 || ana.Aparencia.Efeito != "dourado" {
		t.Errorf("3 épicas deviam dar a Medalha de Honra (honras %d, aparência %+v)", honras, ana.Aparencia)
	}
	// Quem já tem a Medalha de Honra (dada pelo admin) não ganha outra.
	extras.Concedidas = append(extras.Concedidas, Concedida{ID: 4, Jogador: "Ana", Medalha: "heroico:honra", Motivo: "x", Quando: t0})
	ana = achar(t, MontarCompleto(linhas, nil, extras, time.Time{}, t0.Add(time.Hour)), "Ana")
	honras = 0
	for _, c := range ana.Condecoracoes {
		if c.Medalha == "heroico:honra" {
			honras++
		}
	}
	if honras != 1 {
		t.Errorf("honras = %d, queria só a do admin", honras)
	}
}

func TestCatalogoMostraRegraAutomatica(t *testing.T) {
	it, _ := BuscarNoCatalogo("sombrio:emboscador")
	if it.Automatica == "" {
		t.Error("emboscador devia ter regra automática")
	}
	if it, _ := BuscarNoCatalogo("heroico:heroi"); it.Automatica == "" {
		t.Error("Herói agora também é automático (salvar amigo de um NPC)")
	}
	if it, _ := BuscarNoCatalogo("heroico:sabotador"); it.Automatica != "" {
		t.Error("Sabotador continua só pelo admin")
	}
	for id := range regraAutomatica {
		if _, ok := BuscarNoCatalogo(id); !ok {
			t.Errorf("regra para medalha que não existe: %s", id)
		}
	}
}

// O grupo joga junto: as medalhas de combate valem contra NPCs também.
func TestRegrasContraNPC(t *testing.T) {
	t0 := time.Date(2026, 11, 3, 18, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1), perk(t0, "Bia", naEstrada, "Login", 1), perk(t0, "Caio", naEstrada, "Login", 1))
	var eventos []EventoJogo
	add := func(dt time.Duration, jogador, tipo string, mudar func(e *EventoJogo)) {
		eventos = append(eventos, evJogo(t0.Add(dt), jogador, tipo, mudar))
	}
	// Ana: 3 NPCs em 20 min = Ceifador; um deles mirava a Bia = Herói.
	add(0, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" })
	add(10*time.Minute, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc"; e.Salvou = "Bia" })
	add(20*time.Minute, "Ana", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" })
	// Bia: 3 NPCs, mas espalhados em mais de 30 min = nada; o NPC que mirava
	// ela mesma não conta como salvar alguém.
	add(0, "Bia", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc"; e.Salvou = "bia" })
	add(20*time.Minute, "Bia", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" })
	add(45*time.Minute, "Bia", "morte_srv", func(e *EventoJogo) { e.Alvo = "npc" })
	// Caio morreu 2 vezes para NPC e 1 para jogador = Alvo Ambulante; morte por zumbi não conta.
	add(0, "Caio", "morreu", func(e *EventoJogo) { e.Por = "npc" })
	add(time.Hour, "Caio", "morreu", func(e *EventoJogo) { e.Por = "zumbi" })
	add(2*time.Hour, "Caio", "morreu", func(e *EventoJogo) { e.Por = "npc" })
	add(3*time.Hour, "Caio", "morreu", func(e *EventoJogo) { e.Por = "jogador" })
	r := MontarCompleto(linhas, nil, Extras{Eventos: eventos}, time.Time{}, t0.Add(5*time.Hour))
	tem := func(nome, medalha string) int {
		n := 0
		for _, c := range achar(t, r, nome).Condecoracoes {
			if c.Medalha == medalha {
				n++
			}
		}
		return n
	}
	if tem("Ana", "sombrio:ceifador") != 1 || tem("Ana", "heroico:heroi") != 1 {
		t.Errorf("Ana devia ter Ceifador e Herói: %+v", achar(t, r, "Ana").Condecoracoes)
	}
	if tem("Bia", "sombrio:ceifador") != 0 || tem("Bia", "heroico:heroi") != 0 {
		t.Errorf("Bia não devia ganhar nada: %+v", achar(t, r, "Bia").Condecoracoes)
	}
	if tem("Caio", "sombrio:alvo-ambulante") != 1 {
		t.Errorf("Caio devia ter Alvo Ambulante: %+v", achar(t, r, "Caio").Condecoracoes)
	}
}

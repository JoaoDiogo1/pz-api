package ranking

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
)

// Posições dentro das cidades (mapa.go).
const (
	emRosewood   = "8150,11650,0"
	emMuldraugh  = "10800,9800,0"
	emLouisville = "13000,2500,0"
	naEstrada    = "9000,8000,0"
)

func perk(quando time.Time, nome, pos, meio string, horas int) string {
	return fmt.Sprintf("[%s.000] [7656][%s][%s][%s][Hours Survived: %d].", quando.UTC().Format("02-01-06 15:04:05"), nome, pos, meio, horas)
}

func lerLinhas(t *testing.T, texto ...string) []Linha {
	t.Helper()
	linhas, err := LerPerkLog(strings.NewReader(strings.Join(texto, "\n")), time.UTC, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return linhas
}

func achar(t *testing.T, r Ranking, nome string) Jogador {
	t.Helper()
	for _, j := range r.Jogadores {
		if j.Nome == nome {
			return j
		}
	}
	t.Fatalf("jogador %q não está no ranking", nome)
	return Jogador{}
}

func especial(j Jogador, id string) Conquista {
	for _, c := range j.Especiais {
		if c.ID == id {
			return c
		}
	}
	return Conquista{}
}

func trilha(j Jogador, id string) Trilha {
	for _, tr := range j.Trilhas {
		if tr.ID == id {
			return tr
		}
	}
	return Trilha{}
}

func TestCidadeEm(t *testing.T) {
	casos := map[[2]int]string{
		{8150, 11650}: "Rosewood", {10800, 9800}: "Muldraugh", {11900, 6950}: "West Point",
		{6400, 5300}: "Riverside", {10100, 12750}: "March Ridge", {13000, 2500}: "Louisville",
		{9000, 8000}: "", {0, 0}: "",
	}
	for pos, quero := range casos {
		if got := CidadeEm(pos[0], pos[1]); got != quero {
			t.Errorf("CidadeEm(%d, %d) = %q, queria %q", pos[0], pos[1], got, quero)
		}
	}
}

func TestPerkLogLePosicao(t *testing.T) {
	l := lerLinhas(t, "[17-10-26 15:56:43.641] [7656][Corvo][7792,11201,0][Login][Hours Survived: 2].")
	if len(l) != 1 || l[0].X != 7792 || l[0].Y != 11201 {
		t.Fatalf("linhas = %+v", l)
	}
}

func TestVidasCidadesEEspeciaisDoPerkLog(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	h := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Hour) }
	linhas := lerLinhas(t,
		perk(h(0), "Ana", emRosewood, "Login", 0),
		perk(h(1), "Ana", emMuldraugh, "Woodwork][5", 3),
		perk(h(2), "Ana", emMuldraugh, "Died", 10), // morreu cedo e longe de casa
		perk(h(3), "Ana", emLouisville, "Login", 0),
		perk(h(4), "Ana", emLouisville, "Woodwork][6", 30),
		perk(h(1), "Bia", naEstrada, "Login", 50),
	)
	agora := h(10)
	r := Montar(linhas, time.Time{}, agora)
	ana := achar(t, r, "Ana")

	if strings.Join(ana.Cidades, ",") != "Rosewood,Muldraugh,Louisville" {
		t.Errorf("cidades = %v", ana.Cidades)
	}
	if len(ana.Vidas) != 2 || !ana.Vidas[0].Viva || ana.Vidas[0].Numero != 2 || ana.Vidas[1].CidadeMorte != "Muldraugh" || ana.Vidas[1].CidadeInicio != "Rosewood" || ana.Vidas[1].Horas != 10 {
		t.Errorf("vidas = %+v", ana.Vidas)
	}
	for _, id := range []string{"primeiro-dia-ruim", "longe-de-casa", "louisville"} {
		if !especial(ana, id).Obtida {
			t.Errorf("Ana devia ter %s", id)
		}
	}
	if especial(ana, "primeiro-dia-ruim").Pontos != 0 || especial(ana, "louisville").Pontos != 20 {
		t.Error("engraçada não dá pontos; as outras dão 20")
	}
	if tr := trilha(ana, "explorador"); tr.Valor != 3 || tr.Nivel != 2 || tr.NomeNivel != "Prata" {
		t.Errorf("explorador = %+v", tr)
	}
	if r.Mortes[0].Cidade != "Muldraugh" {
		t.Errorf("mural = %+v", r.Mortes)
	}

	// Linha do tempo: chegada às cidades novas (não a primeira), nível 5+ e morte.
	textos := []string{}
	for _, a := range r.LinhaDoTempo {
		textos = append(textos, a.Texto)
	}
	junto := strings.Join(textos, " | ")
	for _, quero := range []string{"Ana chegou a Muldraugh pela primeira vez", "Ana chegou ao nível 6 em Carpintaria", "Ana morreu em Muldraugh depois de 10h de vida", "Ana chegou a Louisville"} {
		if !strings.Contains(junto, quero) {
			t.Errorf("linha do tempo sem %q: %s", quero, junto)
		}
	}
	if strings.Contains(junto, "chegou a Rosewood") {
		t.Error("a primeira cidade não é novidade")
	}
	if !r.LinhaDoTempo[0].Quando.Equal(h(4)) {
		t.Errorf("mais recente primeiro: %+v", r.LinhaDoTempo[0])
	}

	// Pontos: 3 cidades = +45 e 1 especial com pontos já aparecem na conta.
	conta := []string{}
	for _, p := range ana.Conta {
		conta = append(conta, fmt.Sprintf("%s=%v", p.Rotulo, p.Pontos))
	}
	for _, quero := range []string{"3 cidade(s) visitada(s)=45", "2 medalha(s) especial(is)=30"} { // Louisville 20 + longe de casa 10
		if !strings.Contains(strings.Join(conta, "; "), quero) {
			t.Errorf("conta sem %q: %v", quero, conta)
		}
	}
}

func TestTrilhasERaridade(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t,
		perk(t0, "Ana", naEstrada, "Aiming=5, Reloading=4, Doctor=10, Fitness=5", 200),
		perk(t0, "Bia", naEstrada, "Aiming=2, Reloading=2, Doctor=3", 30),
		perk(t0, "Caio", naEstrada, "Aiming=0", 1),
	)
	r := Montar(linhas, time.Time{}, t0.Add(time.Hour))
	ana, bia, caio := achar(t, r, "Ana"), achar(t, r, "Bia"), achar(t, r, "Caio")
	if tr := trilha(ana, "atirador"); tr.Valor != 9 || tr.Nivel != 2 || tr.Raridade != 33 {
		t.Errorf("atirador da Ana = %+v", tr)
	}
	if tr := trilha(bia, "atirador"); tr.Nivel != 1 || tr.Raridade != 67 {
		t.Errorf("atirador da Bia = %+v (bronze: Ana e Bia = 67%%)", tr)
	}
	if tr := trilha(ana, "medico"); tr.Nivel != 4 || tr.NomeNivel != "Diamante" {
		t.Errorf("médico = %+v", tr)
	}
	if tr := trilha(ana, "sobrevivente"); tr.Nivel != 2 {
		t.Errorf("sobrevivente com 200h = %+v (prata a partir de 168h)", tr)
	}
	if tr := trilha(caio, "atirador"); tr.Nivel != 0 || tr.Raridade != 0 {
		t.Errorf("Caio sem medalha = %+v", tr)
	}
	// Só a medalha mais alta de cada trilha conta: atirador prata (25) +
	// médico diamante (100) + sobrevivente prata (25) = 150.
	for _, p := range ana.Conta {
		if strings.Contains(p.Rotulo, "trilha") && (p.Pontos != 150 || p.Rotulo != "3 medalha(s) de trilha") {
			t.Errorf("parcela das trilhas = %+v", p)
		}
	}
	if len(ana.Conquistas) == 0 || ana.Conquistas[0].Raridade != 100 {
		t.Errorf("Primeiros passos (todos têm) devia ter raridade 100: %+v", ana.Conquistas[0])
	}
}

func ev(tipo estatisticas.TipoEvento, nome string, quando time.Time) estatisticas.Evento {
	return estatisticas.Evento{Tipo: tipo, Jogador: nome, Momento: quando}
}

func TestSessoesDoLog(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	eventos := []estatisticas.Evento{
		ev(estatisticas.Entrada, "ana", t0),
		ev(estatisticas.Entrada, "ana", t0.Add(time.Hour)), // repetida: mesma sessão
		ev(estatisticas.Saida, "ana", t0.Add(2*time.Hour)),
		ev(estatisticas.Saida, "bia", t0.Add(3*time.Hour)), // saída sem entrada: ignora
		ev(estatisticas.Entrada, "bia", t0.Add(4*time.Hour)),
		ev(estatisticas.Entrada, "caio", t0.Add(-20*time.Hour)), // sem saída há muito tempo
	}
	s := SessoesDoLog(eventos, t0.Add(5*time.Hour))
	if len(s) != 3 {
		t.Fatalf("sessões = %+v", s)
	}
	got := map[string]time.Duration{}
	for _, x := range s {
		got[x.Jogador] = x.Fim.Sub(x.Inicio)
	}
	if got["ana"] != 2*time.Hour || got["bia"] != time.Hour || got["caio"] != maxSessaoAberta {
		t.Errorf("durações = %v", got)
	}
}

func TestPresencaDaMedalhas(t *testing.T) {
	// 19/10/2026 é segunda. Horários em UTC (Brasília = UTC-3).
	dia := func(d, hora int) time.Time { return time.Date(2026, 10, d, hora, 0, 0, 0, time.UTC) }
	sessoes := []Sessao{
		// Ana: 4 dias seguidos em Brasília (19 a 22), com uma maratona de 5h
		// que passa da meia-noite.
		{"Ana", dia(20, 1), dia(20, 6)}, // 22h às 3h em Brasília: coruja
		{"Ana", dia(21, 20), dia(21, 22)},
		{"Ana", dia(22, 20), dia(22, 22)},
		// Esquadrão: Ana + 3 amigos juntos por 1h30 no dia 22.
		{"Bia", dia(22, 20), dia(22, 22)},
		{"Caio", dia(22, 20), dia(22, 22)},
		{"Duda", dia(22, 20).Add(30 * time.Minute), dia(22, 22)},
		// Lobo solitário: Bia sozinha 11h.
		{"Bia", dia(23, 0), dia(23, 11)},
	}
	linhas := lerLinhas(t,
		perk(dia(20, 1), "Ana", naEstrada, "Login", 1),
		perk(dia(22, 20), "bia", naEstrada, "Login", 1), // nome com outra caixa
		perk(dia(22, 20), "Caio", naEstrada, "Login", 1),
	)
	r := MontarCompleto(linhas, sessoes, Extras{}, time.Time{}, dia(24, 0))
	if !r.TemPresenca {
		t.Error("devia marcar que há presença")
	}
	ana, bia, caio := achar(t, r, "Ana"), achar(t, r, "bia"), achar(t, r, "Caio")
	if ana.HorasOnline != 9 || ana.MaiorSessaoMin != 300 || ana.DiasSeguidos != 4 {
		t.Errorf("Ana: online %v, maior %d min, dias %d", ana.HorasOnline, ana.MaiorSessaoMin, ana.DiasSeguidos)
	}
	for _, id := range []string{"coruja", "maratonista", "esquadrao"} {
		if !especial(ana, id).Obtida {
			t.Errorf("Ana devia ter %s", id)
		}
	}
	if !especial(bia, "lobo-solitario").Obtida || especial(ana, "lobo-solitario").Obtida {
		t.Error("só a Bia ficou 10h sozinha")
	}
	if !especial(caio, "esquadrao").Obtida {
		t.Error("Caio também estava no esquadrão (1h30 com 4 pessoas)")
	}
	if tr := trilha(ana, "constante"); tr.Nivel != 1 {
		t.Errorf("constante = %+v", tr)
	}
	achou := false
	for _, rec := range r.Recordes {
		if rec.Titulo == "Maior maratona" {
			achou = true
			if rec.Valor != "11h" || strings.Join(rec.Jogadores, ",") != "bia" {
				t.Errorf("recorde de maratona = %+v", rec)
			}
		}
	}
	if !achou {
		t.Errorf("recordes = %+v", r.Recordes)
	}
}

func TestDesafioDaSemana(t *testing.T) {
	// A semana de 19/10/2026 (segunda) e a lista girando a partir de 05/01/2026.
	inicio := inicioDaSemana(time.Date(2026, 10, 22, 15, 0, 0, 0, time.UTC))
	if inicio.Weekday() != time.Monday || inicio.Day() != 19 || inicio.Hour() != 0 {
		t.Fatalf("início da semana = %v", inicio)
	}
	// Domingo 23h em Brasília (segunda 2h em UTC) ainda é a semana anterior.
	if d := inicioDaSemana(time.Date(2026, 10, 26, 2, 0, 0, 0, time.UTC)); d.Day() != 19 {
		t.Errorf("domingo à noite em Brasília = semana de %v", d)
	}
	semanas := int(inicio.Sub(referenciaSemanas).Hours() / 24 / 7)
	d := desafios[semanas%len(desafios)]
	if got := desafioDaSemana(inicio); got.titulo != d.titulo {
		t.Errorf("desafio = %s, queria %s", got.titulo, d.titulo)
	}
	if desafioDaSemana(inicio.AddDate(0, 0, 7)).titulo == d.titulo {
		t.Error("o desafio devia trocar na semana seguinte")
	}
}

func TestDesafioCumpridoDaPontos(t *testing.T) {
	// Procura uma semana com o desafio "Aprendizado" (6 níveis quaisquer).
	inicio := referenciaSemanas
	for desafioDaSemana(inicio).titulo != "Aprendizado" {
		inicio = inicio.AddDate(0, 0, 7)
	}
	quando := inicio.Add(30 * time.Hour)
	texto := []string{perk(quando, "Ana", naEstrada, "Woodwork=0", 1)}
	for n := 1; n <= 6; n++ {
		texto = append(texto, perk(quando.Add(time.Duration(n)*time.Minute), "Ana", naEstrada, fmt.Sprintf("Woodwork][%d", n), 1))
	}
	texto = append(texto, perk(quando, "Bia", naEstrada, "Woodwork][1", 1))
	r := Montar(lerLinhas(t, texto...), time.Time{}, quando.Add(time.Hour))
	ana, bia := achar(t, r, "Ana"), achar(t, r, "Bia")
	if r.Desafio == nil || r.Desafio.Titulo != "Aprendizado" || r.Desafio.Pontos != 40 {
		t.Fatalf("desafio = %+v", r.Desafio)
	}
	if !ana.Desafio.Feito || ana.Desafio.Atual != 6 || ana.DesafiosCumpridos != 1 {
		t.Errorf("Ana: %+v, cumpridos %d", ana.Desafio, ana.DesafiosCumpridos)
	}
	if bia.Desafio.Feito || bia.Desafio.Atual != 1 || bia.DesafiosCumpridos != 0 {
		t.Errorf("Bia: %+v, cumpridos %d", bia.Desafio, bia.DesafiosCumpridos)
	}
	// Na semana seguinte o cumprido continua valendo pontos.
	r = Montar(lerLinhas(t, texto...), time.Time{}, quando.AddDate(0, 0, 7))
	if achar(t, r, "Ana").DesafiosCumpridos != 1 || achar(t, r, "Ana").Desafio.Feito {
		t.Errorf("semana seguinte: %+v", achar(t, r, "Ana"))
	}
}

func TestCondecoracoesEPodios(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	desde := t0.Add(-time.Hour)
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1), perk(t0, "Bia", naEstrada, "Login", 1))
	extras := Extras{
		Concedidas: []Concedida{
			{ID: 1, Jogador: "ana", Medalha: "heroico:honra", Motivo: "Defendeu a base", Por: "diogo", Quando: t0},
			{ID: 2, Jogador: "Ana", Medalha: "heroico:honra", Motivo: "De outra temporada", Por: "diogo", Quando: desde.Add(-time.Hour)},
			{ID: 3, Jogador: "Ana", Medalha: "heroico:heroi", Por: "diogo", Quando: t0.Add(-time.Minute)},
			{ID: 4, Jogador: "Ana", Medalha: "heroico:fogo-amigo", Por: "diogo", Quando: t0.Add(-2 * time.Minute)},
			{ID: 5, Jogador: "Ana", Medalha: "saiu:do-catalogo", Por: "diogo", Quando: t0},
		},
		Podios: []Podio{{Temporada: "T1", Fim: desde, Jogadores: []string{"bia", "Ana"}}},
	}
	r := MontarCompleto(linhas, nil, extras, desde, t0.Add(time.Hour))
	ana, bia := achar(t, r, "Ana"), achar(t, r, "Bia")
	if len(ana.Condecoracoes) != 3 || ana.Condecoracoes[0].Nome != "Medalha de Honra" || ana.Condecoracoes[0].Motivo != "Defendeu a base" {
		t.Fatalf("condecorações = %+v (só as da temporada, a mais recente primeiro)", ana.Condecoracoes)
	}
	if !especial(bia, "campeao").Obtida || !especial(bia, "podio").Obtida {
		t.Error("Bia foi campeã")
	}
	if especial(ana, "campeao").Obtida || !especial(ana, "podio").Obtida {
		t.Error("Ana ficou em 2º: pódio sim, campeã não")
	}
	if len(r.HallDaFama) != 1 || r.HallDaFama[0].Temporada != "T1" {
		t.Errorf("hall da fama = %+v", r.HallDaFama)
	}
	tem := false
	for _, p := range ana.Conta {
		if p.Rotulo == "3 condecoração(ões)" && p.Pontos == 190 { // 150 + 40 + 0
			tem = true
		}
	}
	if !tem {
		t.Errorf("conta da Ana sem as condecorações: %+v", ana.Conta)
	}
	if !strings.Contains(r.LinhaDoTempo[0].Texto, "Medalha de Honra") || r.LinhaDoTempo[0].Jogador != "Ana" {
		t.Errorf("linha do tempo = %+v", r.LinhaDoTempo)
	}
	if len(r.Destaques) != 1 || r.Destaques[0].Icone != "🎖️" {
		t.Errorf("destaques = %+v (só a lendária; a rara não entra)", r.Destaques)
	}
	a := ana.Aparencia
	if a.Cor != "amarelo" || a.Efeito != "dourado" || a.Raridade != RaridadeLendaria || strings.Join(a.Emojis, "") != "🎖️🦸🤡" {
		t.Errorf("aparência = %+v", a)
	}
	if ana.Caminho.Titulo != "Paladino" || ana.Caminho.Posicao != 0 {
		t.Errorf("caminho = %+v", ana.Caminho)
	}
	if bia.Aparencia.Cor != "" || len(bia.Aparencia.Emojis) != 0 || bia.Caminho.Titulo != "" {
		t.Errorf("Bia sem condecorações: %+v %+v", bia.Aparencia, bia.Caminho)
	}
	if len(r.Catalogo) != 76 {
		t.Errorf("catálogo com %d medalhas, queria 76 (18 trilhas com as de abates)", len(r.Catalogo))
	}
}

func TestAdminConcedeMedalhasDoJogo(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t, perk(t0, "Ana", naEstrada, "Login", 1))
	base := achar(t, MontarCompleto(linhas, nil, Extras{}, time.Time{}, t0), "Ana")
	extras := Extras{Concedidas: []Concedida{
		{Jogador: "Ana", Medalha: "trilha:atirador", Nivel: 3, Quando: t0},
		{Jogador: "Ana", Medalha: "trilha:atirador", Nivel: 1, Quando: t0}, // nível menor não rebaixa
		{Jogador: "Ana", Medalha: "especial:maratonista", Quando: t0},
		{Jogador: "Ana", Medalha: "especial:maratonista", Quando: t0},
		{Jogador: "Ana", Medalha: "conquista:mestre", Quando: t0},
	}}
	ana := achar(t, MontarCompleto(linhas, nil, extras, time.Time{}, t0), "Ana")
	var atirador Trilha
	for _, tr := range ana.Trilhas {
		if tr.ID == "atirador" {
			atirador = tr
		}
	}
	if atirador.Nivel != 3 || atirador.NomeNivel != "Ouro" || !atirador.Admin {
		t.Errorf("trilha = %+v", atirador)
	}
	if e := especial(ana, "maratonista"); !e.Obtida || !e.Admin || e.Vezes != 2 {
		t.Errorf("especial = %+v", e)
	}
	mestre := false
	for _, c := range ana.Conquistas {
		if c.ID == "mestre" && c.Obtida && c.Admin {
			mestre = true
		}
	}
	if !mestre || ana.TotalConquistas != base.TotalConquistas+1 {
		t.Errorf("conquista mestre não veio do admin: %d → %d", base.TotalConquistas, ana.TotalConquistas)
	}
	if ana.Pontos != base.Pontos+50+36 { // ouro 50 + maratonista 18×2
		t.Errorf("pontos %d → %d", base.Pontos, ana.Pontos)
	}
	if len(ana.Condecoracoes) != 0 {
		t.Errorf("medalhas do jogo não vão para a vitrine de condecorações: %+v", ana.Condecoracoes)
	}
}

func TestAparenciaECaminho(t *testing.T) {
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	linhas := lerLinhas(t, perk(t0, "Sly", naEstrada, "Login", 1), perk(t0, "Bia", naEstrada, "Login", 1))
	extras := Extras{
		Concedidas: []Concedida{
			{Jogador: "Sly", Medalha: "sombrio:cacador-noturno", Quando: t0.Add(-3 * time.Minute)},
			{Jogador: "Sly", Medalha: "sombrio:cacador-noturno", Quando: t0.Add(-2 * time.Minute)},
			{Jogador: "Sly", Medalha: "heroico:provedor", Quando: t0.Add(-time.Minute)},
			{Jogador: "Bia", Medalha: "heroico:honra", Motivo: "x", Quando: t0.Add(-time.Minute)},
			{Jogador: "Bia", Medalha: "sombrio:marca-do-ceifador", Motivo: "y", Quando: t0},
		},
		Visuais: map[string]Visual{"sly": {Efeito: "nenhum", Emojis: []string{"🐺"}, Titulo: "O Açougueiro"}},
	}
	r := MontarCompleto(linhas, nil, extras, time.Time{}, t0)
	sly, bia := achar(t, r, "Sly"), achar(t, r, "Bia")
	// Sombria comum não pinta o nome: a cor vem da heroica comum (verde).
	if sly.Aparencia.Cor != "verde" || sly.Aparencia.Efeito != "" || strings.Join(sly.Aparencia.Emojis, "") != "🐺" ||
		sly.Aparencia.Titulo != "O Açougueiro" || !sly.Aparencia.Personalizada {
		t.Errorf("Sly = %+v", sly.Aparencia)
	}
	if sly.Caminho.Sombrio != 30 || sly.Caminho.Heroico != 12 || sly.Caminho.Titulo != "Lenda Sombria" {
		t.Errorf("caminho do Sly = %+v", sly.Caminho)
	}
	// Sombria épica pinta o nome de vermelho (sem efeito).
	r2 := MontarCompleto(linhas, nil, Extras{Concedidas: []Concedida{{Jogador: "Sly", Medalha: "sombrio:ceifador", Quando: t0}}}, time.Time{}, t0)
	if a := achar(t, r2, "Sly").Aparencia; a.Cor != "vermelho" || a.Efeito != "" || len(r2.Destaques) != 1 {
		t.Errorf("sombria épica = %+v, destaques %d", a, len(r2.Destaques))
	}
	// Duas lendárias: vale a mais recente (Marca do Ceifador).
	if bia.Aparencia.Cor != "vermelho" || bia.Aparencia.Efeito != "sangue" || bia.Caminho.Titulo != "Anti-herói" {
		t.Errorf("Bia = %+v %+v", bia.Aparencia, bia.Caminho)
	}
}

func TestLeitorUsaLogDeUsuarios(t *testing.T) {
	pasta := t.TempDir()
	escrever := func(nome string, linhas ...string) {
		t.Helper()
		caminho := filepath.Join(pasta, nome)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(strings.Join(linhas, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escrever("logs_2026-10-20/2026-10-20_10-00_PerkLog.txt", "[20-10-26 10:00:00.000] [1][Ana][1,1,0][Login][Hours Survived: 1].")
	// Execução antiga: Ana entrou e o servidor caiu sem a saída; fecha no
	// último registro daquele arquivo (11h).
	escrever("logs_2026-10-20/2026-10-20_10-00_user.txt",
		`[20-10-26 10:00:00.000] 7656 "Ana" fully connected (1,1,0).`,
		`[20-10-26 11:00:00.000] 7656 "Bia" disconnected player (1,1,0).`)
	// Execução atual: Ana online desde 12h; conta até agora (14h).
	escrever("logs_2026-10-20/2026-10-20_12-00_user.txt", `[20-10-26 12:00:00.000] 7656 "ana" fully connected (1,1,0).`)

	l := NewLeitor(pasta, utc)
	l.agora = func() time.Time { return time.Date(2026, 10, 20, 14, 0, 0, 0, utc) }
	r, err := l.Ler(time.Time{}, Extras{Concedidas: []Concedida{{Jogador: "Ana", Medalha: "heroico:heroi", Quando: time.Date(2026, 10, 20, 9, 0, 0, 0, utc)}}})
	if err != nil {
		t.Fatal(err)
	}
	ana := achar(t, r, "Ana")
	if ana.HorasOnline != 3 || len(ana.Condecoracoes) != 1 {
		t.Errorf("Ana: %vh online (queria 1h + 2h), condecorações %d", ana.HorasOnline, len(ana.Condecoracoes))
	}
}

func TestPontosDiversificados(t *testing.T) {
	faixa := map[string][2]int{
		RaridadeComum: {10, 18}, RaridadeSombria: {10, 18}, RaridadeRara: {25, 40}, RaridadeSombriaRara: {25, 40},
		RaridadeEpica: {55, 80}, RaridadeSombriaEpica: {55, 80}, RaridadeLendaria: {150, 150}, RaridadeLendariaSombria: {150, 150},
		RaridadeZoeira: {0, 0}, RaridadeSombriaZoeira: {0, 0},
	}
	valores := map[int]int{}
	for _, it := range Catalogo() {
		if it.Grupo != GrupoHeroico && it.Grupo != GrupoSombrio {
			continue
		}
		f, ok := faixa[it.Raridade]
		if !ok || it.Pontos < f[0] || it.Pontos > f[1] {
			t.Errorf("%s (%s) vale %d, fora da faixa %v", it.ID, it.Raridade, it.Pontos, f)
		}
		if it.Pontos > 0 && it.Pontos < 150 {
			valores[it.Pontos]++
		}
	}
	for v, n := range valores {
		if n > 2 {
			t.Errorf("%d condecorações valem %d: o valor devia ser mais variado", n, v)
		}
	}
	if it, _ := BuscarNoCatalogo("especial:campeao"); it.Pontos != 80 {
		t.Errorf("campeão = %d", it.Pontos)
	}
	if it, _ := BuscarNoCatalogo("especial:lapides"); it.Pontos != 0 {
		t.Errorf("colecionador de lápides é engraçada: %d", it.Pontos)
	}
}

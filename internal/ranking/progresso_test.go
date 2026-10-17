package ranking

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func jogador(vivo bool, horas, maior, niveis, mortes int, titulos ...string) *Jogador {
	return &Jogador{Nome: "x", Vivo: vivo, HorasVivo: horas, MaiorVida: maior, SomaNiveis: niveis, Mortes: mortes, Titulos: titulos, habilidades: map[string]int{}}
}

func TestPontos(t *testing.T) {
	casos := []struct {
		nome  string
		j     *Jogador
		quero int
	}{
		{"vivo, sem nada", jogador(true, 10, 10, 0, 0), 15},                      // 10 + 5
		{"exemplo da conversa", jogador(true, 52, 52, 9, 0, "Carpintaria"), 143}, // 52 + 26 + 45 + 20
		{"morto não soma a vida atual", jogador(false, 41, 41, 0, 0), 21},        // 20,5 arredonda para 21
		{"nunca fica negativo", jogador(false, 0, 10, 0, 3), 0},
	}
	for _, c := range casos {
		calcularPontos(c.j)
		if c.j.Pontos != c.quero {
			t.Errorf("%s: %d pontos, queria %d (conta %+v)", c.nome, c.j.Pontos, c.quero, c.j.Conta)
		}
	}
	j := jogador(true, 52, 52, 9, 1, "Carpintaria")
	calcularPontos(j)
	rotulos := []string{}
	for _, p := range j.Conta {
		rotulos = append(rotulos, fmt.Sprintf("%s=%v", p.Rotulo, p.Pontos))
	}
	if got := strings.Join(rotulos, "; "); got != "52h na vida atual=52; maior vida: 52h=26; 9 níveis de habilidade=45; 1 título(s) de especialista=20; 1 morte(s)=-30" {
		t.Errorf("conta = %s", got)
	}
}

func TestPatenteExigePontosEDesafio(t *testing.T) {
	// Pontos de Veterano (250+), mas sem a vida de 72h: fica em Batedor.
	j := jogador(true, 60, 60, 40, 0, "Carpintaria", "Pesca", "Mecânica")
	calcularPontos(j)
	calcularPatente(j)
	if j.Pontos < 250 || j.Patente.Nome != "Batedor" {
		t.Fatalf("%d pontos, patente %q; queria Batedor (falta a vida de 72h)", j.Pontos, j.Patente.Nome)
	}
	if j.Proxima == nil || j.Proxima.Nome != "Veterano" || len(j.Proxima.Requisitos) != 2 {
		t.Fatalf("próxima = %+v", j.Proxima)
	}
	pontos, desafio := j.Proxima.Requisitos[0], j.Proxima.Requisitos[1]
	if !pontos.Feito || desafio.Feito || desafio.Atual != 60 || desafio.Precisa != 72 {
		t.Errorf("requisitos = %+v", j.Proxima.Requisitos)
	}

	novato := jogador(true, 1, 1, 0, 0)
	calcularPontos(novato)
	calcularPatente(novato)
	if novato.Patente.Nivel != 1 || novato.Patente.Nome != "Recém-chegado" || novato.Proxima.Nome != "Sobrevivente" {
		t.Errorf("novato = %+v / %+v", novato.Patente, novato.Proxima)
	}

	mito := jogador(true, 200, 200, 80, 0, "a", "b", "c")
	calcularPontos(mito)
	calcularPatente(mito)
	if mito.Patente.Nome != "Mito do apocalipse" || mito.Proxima != nil {
		t.Errorf("mito = %+v / %+v", mito.Patente, mito.Proxima)
	}
}

func TestConquistas(t *testing.T) {
	j := jogador(true, 30, 50, 12, 1)
	j.habilidades = map[string]int{"Woodwork": 3, "Doctor": 2, "Cooking": 2, "Sneak": 2, "Aiming": 2, "Fitness": 7, "Strength": 5}
	calcularConquistas(j)
	obtidas := map[string]bool{}
	for _, c := range j.Conquistas {
		obtidas[c.ID] = c.Obtida
	}
	quero := map[string]bool{
		"primeiros-passos": true, "um-dia": true, "tres-dias": false, "intocavel": false, "fenix": true,
		"aprendiz": true, "polivalente": true, "carpinteiro": true, "medico": false, "atleta": true, "mestre": false,
	}
	for id, q := range quero {
		if obtidas[id] != q {
			t.Errorf("%s = %v, queria %v", id, obtidas[id], q)
		}
	}
	if len(j.Conquistas) != len(conquistas) {
		t.Errorf("todas as conquistas devem vir (obtidas ou não): %d", len(j.Conquistas))
	}
}

func TestDestaqueDaSemana(t *testing.T) {
	agora := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	f := func(dias int) string {
		return agora.Add(-time.Duration(dias) * 24 * time.Hour).Format("02-01-06 15:04:05")
	}
	log := strings.Join([]string{
		// Ana: foto antiga (antes da janela) com 4 níveis; agora 9 => ganhou 5.
		fmt.Sprintf("[%s.000] [1][Ana][1,1,0][Woodwork=2, Doctor=2][Hours Survived: 10].", f(10)),
		fmt.Sprintf("[%s.000] [1][Ana][1,1,0][Woodwork=5, Doctor=4][Hours Survived: 90].", f(2)),
		// Bia: só aparece dentro da janela; a primeira foto é a base => ganhou 1.
		fmt.Sprintf("[%s.000] [2][Bia][1,1,0][Woodwork=3, Doctor=0][Hours Survived: 5].", f(3)),
		fmt.Sprintf("[%s.000] [2][Bia][1,1,0][Doctor][1][Hours Survived: 6].", f(1)),
		// Caio: nada novo na semana.
		fmt.Sprintf("[%s.000] [3][Caio][1,1,0][Woodwork=4][Hours Survived: 30].", f(9)),
	}, "\n")
	linhas, err := LerPerkLog(strings.NewReader(log), time.UTC, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	r := Montar(linhas, time.Time{}, agora)
	ganhos := map[string]int{}
	for _, j := range r.Jogadores {
		ganhos[j.Nome] = j.NiveisSemana
	}
	if ganhos["Ana"] != 5 || ganhos["Bia"] != 1 || ganhos["Caio"] != 0 {
		t.Errorf("níveis na semana = %v", ganhos)
	}
	if r.Destaque == nil || strings.Join(r.Destaque.Jogadores, ",") != "Ana" || r.Destaque.Niveis != 5 {
		t.Errorf("destaque = %+v", r.Destaque)
	}
	if r.Jogadores[0].Nome != "Ana" {
		t.Errorf("Ana devia liderar por pontos: %+v", r.Jogadores[0])
	}
}

func TestRegrasEscritasComVirgula(t *testing.T) {
	r := regrasDePontos()
	if r[0] != "+1 por hora da vida atual" || r[1] != "+0,5 por hora da maior vida da temporada" || !strings.HasPrefix(r[4], "-30 por morte") {
		t.Errorf("regras = %q", r)
	}
	if len(listaPatentes()) != len(patentes) || listaPatentes()[3].Requisitos[1].Precisa != 72 {
		t.Errorf("patentes = %+v", listaPatentes())
	}
}

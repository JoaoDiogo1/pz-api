package estatisticas

import (
	"strings"
	"testing"
	"time"
)

// Linhas no formato conhecido do Build 41 (AJUSTAR: trocar por linhas reais do B42).
const (
	linhaEntrada = `[13-10-26 20:05:12.345] 76561198000000001 "Diogo" fully connected (10000,10000,0).`
	linhaSaida   = `[13-10-26 22:40:01.002] 76561198000000001 "Diogo" disconnected player (10050,10020,0).`
	linhaOutra   = `[13-10-26 20:04:59.900] 76561198000000001 "Diogo" attempting to join.`
)

func TestParsearLinha(t *testing.T) {
	casos := []struct {
		nome        string
		linha       string
		querOK      bool
		querErro    bool
		querTipo    TipoEvento
		querJogador string
		querMomento time.Time
	}{
		{"entrada", linhaEntrada, true, false, Entrada, "Diogo",
			time.Date(2026, 10, 13, 20, 5, 12, 345_000_000, time.UTC)},
		{"saida", linhaSaida, true, false, Saida, "Diogo",
			time.Date(2026, 10, 13, 22, 40, 1, 2_000_000, time.UTC)},
		{"entrada com CRLF", linhaEntrada + "\r", true, false, Entrada, "Diogo",
			time.Date(2026, 10, 13, 20, 5, 12, 345_000_000, time.UTC)},
		{"nome com espaco", `[13-10-26 20:05:12.345] 765 "Corvo Negro" fully connected (1,1,0).`, true, false, Entrada, "Corvo Negro",
			time.Date(2026, 10, 13, 20, 5, 12, 345_000_000, time.UTC)},
		{"outra acao e ignorada", linhaOutra, false, false, "", "", time.Time{}},
		{"linha de boot e ignorada", "*** SERVER STARTED ****", false, false, "", "", time.Time{}},
		{"linha vazia e ignorada", "", false, false, "", "", time.Time{}},
		{"momento invalido", `[99-99-26 20:05:12.345] 765 "Diogo" fully connected (1,1,0).`, false, true, "", "", time.Time{}},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			evento, ok, err := ParsearLinha(c.linha, time.UTC)
			if (err != nil) != c.querErro {
				t.Fatalf("erro = %v, queria erro? %v", err, c.querErro)
			}
			if ok != c.querOK {
				t.Fatalf("ok = %v, queria %v", ok, c.querOK)
			}
			if !ok {
				return
			}
			if evento.Tipo != c.querTipo {
				t.Errorf("tipo = %q, queria %q", evento.Tipo, c.querTipo)
			}
			if evento.Jogador != c.querJogador {
				t.Errorf("jogador = %q, queria %q", evento.Jogador, c.querJogador)
			}
			if !evento.Momento.Equal(c.querMomento) {
				t.Errorf("momento = %v, queria %v", evento.Momento, c.querMomento)
			}
		})
	}
}

func TestParsearLinhaUsaOFuso(t *testing.T) {
	fortaleza := time.FixedZone("UTC-3", -3*60*60)
	evento, ok, err := ParsearLinha(linhaEntrada, fortaleza)
	if err != nil || !ok {
		t.Fatalf("ok = %v, erro = %v", ok, err)
	}
	quer := time.Date(2026, 10, 13, 23, 5, 12, 345_000_000, time.UTC)
	if !evento.Momento.Equal(quer) {
		t.Errorf("momento em UTC = %v, queria %v", evento.Momento.UTC(), quer)
	}
}

func TestParsearLog(t *testing.T) {
	log := strings.Join([]string{
		linhaOutra,
		linhaEntrada,
		"*** SERVER STARTED ****",
		`[99-99-26 20:05:12.345] 765 "Bugado" fully connected (1,1,0).`,
		linhaSaida,
	}, "\n")

	eventos, descartadas, err := ParsearLog(strings.NewReader(log), time.UTC)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if descartadas != 1 {
		t.Errorf("descartadas = %d, queria 1", descartadas)
	}
	if len(eventos) != 2 {
		t.Fatalf("eventos = %d, queria 2", len(eventos))
	}
	if eventos[0].Tipo != Entrada || eventos[1].Tipo != Saida {
		t.Errorf("ordem errada: %v, %v", eventos[0].Tipo, eventos[1].Tipo)
	}
}

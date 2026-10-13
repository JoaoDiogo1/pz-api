package estatisticas

import (
	"testing"
	"time"
)

// as monta um horário do dia 13/10/2026 em UTC, para os testes ficarem curtos.
func as(hora, minuto int) time.Time {
	return time.Date(2026, 10, 13, hora, minuto, 0, 0, time.UTC)
}

func entrou(jogador string, momento time.Time) Evento {
	return Evento{Tipo: Entrada, Jogador: jogador, Momento: momento}
}

func saiu(jogador string, momento time.Time) Evento {
	return Evento{Tipo: Saida, Jogador: jogador, Momento: momento}
}

// resumo procura o jogador no resultado e falha o teste se ele não estiver lá.
func resumo(t *testing.T, est Estatisticas, jogador string) ResumoJogador {
	t.Helper()
	for _, r := range est.Jogadores {
		if r.Jogador == jogador {
			return r
		}
	}
	t.Fatalf("jogador %q não aparece nas estatísticas", jogador)
	return ResumoJogador{}
}

func TestAgregarSessaoSimples(t *testing.T) {
	est := Agregar([]Evento{
		entrou("Diogo", as(20, 0)),
		saiu("Diogo", as(22, 30)),
	}, as(23, 0))

	r := resumo(t, est, "Diogo")
	if r.MinutosJogados != 150 || r.Sessoes != 1 || r.Online {
		t.Errorf("resumo = %+v, queria 150 min, 1 sessão, offline", r)
	}
	if !r.UltimaEntrada.Equal(as(20, 0)) {
		t.Errorf("última entrada = %v, queria 20:00", r.UltimaEntrada)
	}
	if est.TotalSessoes != 1 || est.PicoSimultaneo != 1 {
		t.Errorf("total = %d, pico = %d, queria 1 e 1", est.TotalSessoes, est.PicoSimultaneo)
	}
}

func TestAgregarSomaSessoes(t *testing.T) {
	est := Agregar([]Evento{
		entrou("Diogo", as(10, 0)),
		saiu("Diogo", as(11, 0)),
		entrou("Diogo", as(20, 0)),
		saiu("Diogo", as(20, 45)),
	}, as(23, 0))

	r := resumo(t, est, "Diogo")
	if r.MinutosJogados != 105 || r.Sessoes != 2 {
		t.Errorf("minutos = %d, sessões = %d, queria 105 e 2", r.MinutosJogados, r.Sessoes)
	}
	if !r.UltimaEntrada.Equal(as(20, 0)) {
		t.Errorf("última entrada = %v, queria 20:00", r.UltimaEntrada)
	}
}

func TestAgregarSessaoAbertaContaAteOFim(t *testing.T) {
	est := Agregar([]Evento{entrou("Diogo", as(21, 0))}, as(22, 30))

	r := resumo(t, est, "Diogo")
	if !r.Online || r.MinutosJogados != 90 {
		t.Errorf("online = %v, minutos = %d, queria true e 90", r.Online, r.MinutosJogados)
	}
}

func TestAgregarAteAntesDoInicioNaoDaTempoNegativo(t *testing.T) {
	est := Agregar([]Evento{entrou("Diogo", as(21, 0))}, as(20, 0))

	if r := resumo(t, est, "Diogo"); r.MinutosJogados != 0 {
		t.Errorf("minutos = %d, queria 0", r.MinutosJogados)
	}
}

func TestAgregarSaidaSemEntradaEIgnorada(t *testing.T) {
	est := Agregar([]Evento{saiu("Pedro", as(20, 0))}, as(23, 0))

	if len(est.Jogadores) != 0 || est.TotalSessoes != 0 {
		t.Errorf("jogadores = %+v, total = %d, queria vazio", est.Jogadores, est.TotalSessoes)
	}
}

func TestAgregarEntradaRepetidaContinuaAMesmaSessao(t *testing.T) {
	est := Agregar([]Evento{
		entrou("Diogo", as(20, 0)),
		entrou("Diogo", as(20, 30)),
		saiu("Diogo", as(21, 0)),
	}, as(23, 0))

	r := resumo(t, est, "Diogo")
	if r.Sessoes != 1 || r.MinutosJogados != 60 {
		t.Errorf("sessões = %d, minutos = %d, queria 1 e 60", r.Sessoes, r.MinutosJogados)
	}
}

func TestAgregarOrdenaEventosForaDeOrdem(t *testing.T) {
	est := Agregar([]Evento{
		saiu("Diogo", as(22, 0)),
		entrou("Diogo", as(20, 0)),
	}, as(23, 0))

	if r := resumo(t, est, "Diogo"); r.MinutosJogados != 120 || r.Online {
		t.Errorf("minutos = %d, online = %v, queria 120 e false", r.MinutosJogados, r.Online)
	}
}

func TestAgregarPicoSimultaneo(t *testing.T) {
	est := Agregar([]Evento{
		entrou("Ana", as(20, 0)),
		entrou("Bia", as(21, 0)),
		entrou("Caio", as(22, 0)), // chega no mesmo instante em que a Ana sai...
		saiu("Ana", as(22, 0)),    // ...e vem depois na lista: o pico não pode virar 3
		saiu("Bia", as(23, 0)),
		saiu("Caio", as(23, 30)),
	}, as(23, 59))

	if est.PicoSimultaneo != 2 {
		t.Errorf("pico = %d, queria 2", est.PicoSimultaneo)
	}
	if est.TotalSessoes != 3 {
		t.Errorf("total = %d, queria 3", est.TotalSessoes)
	}
}

func TestAgregarOrdemDoResultado(t *testing.T) {
	est := Agregar([]Evento{
		entrou("Caio", as(20, 0)), saiu("Caio", as(20, 30)),
		entrou("Ana", as(20, 0)), saiu("Ana", as(21, 0)),
		entrou("Bia", as(21, 0)), saiu("Bia", as(21, 30)),
	}, as(23, 0))

	quer := []string{"Ana", "Bia", "Caio"} // Ana tem mais tempo; Bia e Caio empatam e vão em ordem alfabética
	if len(est.Jogadores) != len(quer) {
		t.Fatalf("jogadores = %d, queria %d", len(est.Jogadores), len(quer))
	}
	for i, nome := range quer {
		if est.Jogadores[i].Jogador != nome {
			t.Errorf("posição %d = %q, queria %q", i, est.Jogadores[i].Jogador, nome)
		}
	}
}

func TestAgregarSemEventosDevolveListaVazia(t *testing.T) {
	est := Agregar(nil, as(23, 0))

	if est.Jogadores == nil {
		t.Error("Jogadores é nil; queria lista vazia (vira [] no JSON)")
	}
	if !est.CalculadoAte.Equal(as(23, 0)) {
		t.Errorf("calculado até = %v, queria 23:00", est.CalculadoAte)
	}
}

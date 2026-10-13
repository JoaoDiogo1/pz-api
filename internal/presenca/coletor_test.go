package presenca

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// consultorFalso é o "dublê" de ConsultorJogadores: devolve o que o teste mandar.
type consultorFalso struct {
	jogadores []string
	err       error
	temPrazo  bool // o contexto recebido tinha prazo?
}

func (f *consultorFalso) ListarJogadores(ctx context.Context) ([]string, error) {
	_, f.temPrazo = ctx.Deadline()
	return f.jogadores, f.err
}

func novoColetorDeTeste(f *consultorFalso) *Coletor {
	c := NewColetor(f)
	c.agora = func() time.Time { return time.Date(2026, 10, 13, 13, 0, 0, 0, time.UTC) }
	return c
}

func TestFotoInicialIndisponivel(t *testing.T) {
	c := novoColetorDeTeste(&consultorFalso{})

	got := c.Atual()
	if got.Disponivel {
		t.Error("Disponivel = true antes da primeira consulta")
	}
	if got.Jogadores == nil || len(got.Jogadores) != 0 {
		t.Errorf("Jogadores = %#v, want lista vazia não-nil", got.Jogadores)
	}
	if !got.AtualizadoEm.IsZero() {
		t.Errorf("AtualizadoEm = %v, want zero", got.AtualizadoEm)
	}
}

func TestAtualizarGuardaJogadores(t *testing.T) {
	c := novoColetorDeTeste(&consultorFalso{jogadores: []string{"Diogo", "Amigo"}})

	c.atualizar(t.Context())

	got := c.Atual()
	if !got.Disponivel {
		t.Fatal("Disponivel = false depois de consulta com sucesso")
	}
	if want := []string{"Diogo", "Amigo"}; !slices.Equal(got.Jogadores, want) {
		t.Errorf("Jogadores = %q, want %q", got.Jogadores, want)
	}
	if want := time.Date(2026, 10, 13, 13, 0, 0, 0, time.UTC); !got.AtualizadoEm.Equal(want) {
		t.Errorf("AtualizadoEm = %v, want %v", got.AtualizadoEm, want)
	}
}

func TestAtualizarComErroMarcaIndisponivelELimpaLista(t *testing.T) {
	falso := &consultorFalso{jogadores: []string{"Diogo"}}
	c := novoColetorDeTeste(falso)
	c.atualizar(t.Context()) // primeira consulta: sucesso

	falso.jogadores, falso.err = nil, errors.New("conexão recusada")
	c.atualizar(t.Context()) // segunda: falha

	got := c.Atual()
	if got.Disponivel {
		t.Error("Disponivel = true depois de consulta com erro")
	}
	if got.Jogadores == nil || len(got.Jogadores) != 0 {
		t.Errorf("Jogadores = %#v, want lista vazia (sem jogadores velhos)", got.Jogadores)
	}
}

func TestAtualizarEntregaPrazoNaConsulta(t *testing.T) {
	falso := &consultorFalso{}
	c := novoColetorDeTeste(falso)

	c.atualizar(t.Context())

	if !falso.temPrazo {
		t.Error("a consulta recebeu um contexto sem prazo (faltou WithTimeout)")
	}
}

func TestAtualDevolveCopiaIndependente(t *testing.T) {
	c := novoColetorDeTeste(&consultorFalso{jogadores: []string{"Diogo"}})
	c.atualizar(t.Context())

	primeira := c.Atual()
	primeira.Jogadores[0] = "ALTERADO"

	if got := c.Atual().Jogadores[0]; got != "Diogo" {
		t.Errorf("o coletor foi alterado por fora: Jogadores[0] = %q", got)
	}
}

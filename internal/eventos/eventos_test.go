package eventos

import (
	"context"
	"errors"
	"testing"
	"time"
)

type bancoFalso struct {
	eventos []Evento
	err     error
}

func (b *bancoFalso) InserirEvento(ctx context.Context, e Evento) error {
	if b.err != nil {
		return b.err
	}
	b.eventos = append(b.eventos, e)
	return nil
}

func (b *bancoFalso) ListarEventos(ctx context.Context, limite int) ([]Evento, error) {
	return b.eventos, nil
}

func TestRegistrarAnotaComHorarioUTC(t *testing.T) {
	b := &bancoFalso{}
	r := New(b)
	fuso := time.FixedZone("BRT", -3*3600)
	r.agora = func() time.Time { return time.Date(2026, 10, 16, 21, 0, 0, 0, fuso) }

	r.Registrar("diogo", TipoLigar, "pediu pelo painel")

	if len(b.eventos) != 1 {
		t.Fatalf("eventos = %d", len(b.eventos))
	}
	e := b.eventos[0]
	if e.Quem != "diogo" || e.Tipo != TipoLigar || e.Quando.Location() != time.UTC || e.Quando.Hour() != 0 {
		t.Errorf("evento = %+v", e)
	}
}

func TestRegistroNilNaoFazNada(t *testing.T) {
	var r *Registro
	r.Registrar("x", TipoAPI, "não pode entrar em pânico")
}

func TestErroDoBancoNaoPropaga(t *testing.T) {
	r := New(&bancoFalso{err: errors.New("disco cheio")})
	r.Registrar("vigia", TipoDesligar, "vazio há 30m") // só loga
}

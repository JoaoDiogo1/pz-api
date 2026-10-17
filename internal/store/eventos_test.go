package store

import (
	"context"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/eventos"
)

func TestEventosGravarEListar(t *testing.T) {
	s, err := Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatal(err)
	}

	base := time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC)
	for i, quem := range []string{"porteiro", "diogo", "vigia"} {
		e := eventos.Evento{Quando: base.Add(time.Duration(i) * time.Minute), Quem: quem, Tipo: eventos.TipoLigar, Detalhe: "d"}
		if err := s.InserirEvento(ctx, e); err != nil {
			t.Fatal(err)
		}
	}

	lista, err := s.ListarEventos(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 2 || lista[0].Quem != "vigia" || lista[1].Quem != "diogo" {
		t.Fatalf("lista = %+v (esperava os 2 mais recentes, do mais novo ao mais velho)", lista)
	}
	if !lista[0].Quando.Equal(base.Add(2 * time.Minute)) {
		t.Errorf("quando = %v", lista[0].Quando)
	}
}

func TestEventosGuardaSoOsMaisRecentes(t *testing.T) {
	s, err := Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxEventos+10; i++ {
		if err := s.InserirEvento(ctx, eventos.Evento{Quando: time.Now(), Quem: "x", Tipo: eventos.TipoAPI}); err != nil {
			t.Fatal(err)
		}
	}
	lista, _ := s.ListarEventos(ctx, maxEventos*2)
	if len(lista) != maxEventos {
		t.Errorf("guardou %d, esperava %d", len(lista), maxEventos)
	}
}

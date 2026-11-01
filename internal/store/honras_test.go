package store

import (
	"context"
	"testing"
	"time"
)

func TestHonras(t *testing.T) {
	s, err := Open(t.TempDir() + "/honras.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatal(err)
	}
	if lista, err := s.ListarHonras(ctx, time.Time{}); err != nil || len(lista) != 0 {
		t.Fatalf("banco novo: %v, %v", lista, err)
	}
	t1 := time.Date(2026, 10, 10, 20, 0, 0, 0, time.UTC)
	t2 := t1.AddDate(0, 0, 10)
	for _, h := range []Honra{
		{Jogador: "Ana", Motivo: "Defendeu a base", Por: "diogo", Quando: t2},
		{Jogador: "Bia", Motivo: "Salvou o grupo", Por: "diogo", Quando: t1},
	} {
		if err := s.InserirHonra(ctx, h); err != nil {
			t.Fatal(err)
		}
	}
	todas, err := s.ListarHonras(ctx, time.Time{})
	if err != nil || len(todas) != 2 || todas[0].Jogador != "Bia" || !todas[1].Quando.Equal(t2) || todas[1].Por != "diogo" {
		t.Fatalf("todas = %+v, %v (da mais antiga para a mais recente)", todas, err)
	}
	recentes, err := s.ListarHonras(ctx, t1.Add(time.Hour))
	if err != nil || len(recentes) != 1 || recentes[0].Motivo != "Defendeu a base" {
		t.Errorf("desde = %+v, %v", recentes, err)
	}
}

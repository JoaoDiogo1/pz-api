package store

import (
	"context"
	"testing"
	"time"
)

func TestTemporadas(t *testing.T) {
	s, err := Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatal(err)
	}

	if atual, err := s.TemporadaAtual(ctx); err != nil || atual != nil {
		t.Fatalf("sem temporada: %+v, %v", atual, err)
	}

	inicio1 := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	if err := s.AbrirTemporada(ctx, "Temporada 1", inicio1, inicio1, ""); err != nil {
		t.Fatal(err)
	}
	atual, err := s.TemporadaAtual(ctx)
	if err != nil || atual == nil || atual.Nome != "Temporada 1" || !atual.Inicio.Equal(inicio1) || atual.Fim != nil {
		t.Fatalf("atual = %+v, %v", atual, err)
	}

	fim := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	if err := s.AbrirTemporada(ctx, "Temporada 2", fim, fim, `{"jogadores":[]}`); err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListarTemporadas(ctx)
	if err != nil || len(lista) != 2 {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	nova, velha := lista[0], lista[1]
	if nova.Nome != "Temporada 2" || nova.Fim != nil || nova.Foto != "" {
		t.Errorf("nova = %+v", nova)
	}
	if velha.Fim == nil || !velha.Fim.Equal(fim) || velha.Foto != `{"jogadores":[]}` {
		t.Errorf("velha (encerrada com foto) = %+v", velha)
	}
	if atual, _ := s.TemporadaAtual(ctx); atual == nil || atual.Nome != "Temporada 2" {
		t.Errorf("atual depois de trocar = %+v", atual)
	}
}

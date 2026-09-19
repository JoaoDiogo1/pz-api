package auth

import (
	"context"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/store"
)

func TestCriarUsuario(t *testing.T) {
	caminho := t.TempDir() + "/teste.db"

	s, err := store.Open(caminho)
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	defer s.Close()

	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}

	g := NewGerenciadorUsuarios(s)

	if err := g.CriarUsuario(ctx, "diogo", "senha-secreta", true); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}
}

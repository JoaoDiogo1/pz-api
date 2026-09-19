package auth

import (
	"context"
	"errors"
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

func TestAutenticar(t *testing.T) {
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
	if err := g.CriarUsuario(ctx, "diogo", "senha-correta", true); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}

	t.Run("senha correta", func(t *testing.T) {
		u, err := g.Autenticar(ctx, "diogo", "senha-correta")
		if err != nil {
			t.Fatalf("autenticar: %v", err)
		}
		if !u.Admin {
			t.Errorf("esperava usuario admin")
		}
	})

	t.Run("senha errada", func(t *testing.T) {
		_, err := g.Autenticar(ctx, "diogo", "senha-invalida")
		if !errors.Is(err, ErrCredenciaisInvalidas) {
			t.Errorf("esperava ErrCredenciaisInvalidas, obteve: %v", err)
		}
	})

	t.Run("usuario inexistente", func(t *testing.T) {
		_, err := g.Autenticar(ctx, "fantasma", "qualquer-senha")
		if !errors.Is(err, ErrCredenciaisInvalidas) {
			t.Errorf("esperava ErrCredenciaisInvalidas, obteve: %v", err)
		}
	})
}

func TestRemoverUsuario(t *testing.T) {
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
	if err := g.CriarUsuario(ctx, "removivel", "senha-qualquer", false); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}

	if err := g.RemoverUsuario(ctx, "removivel"); err != nil {
		t.Fatalf("remover usuario: %v", err)
	}
}

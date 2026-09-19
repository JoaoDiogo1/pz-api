package store

import (
	"context"
	"testing"
)

func TestCriarTabelas(t *testing.T) {
	caminho := t.TempDir() + "/teste.db"

	s, err := Open(caminho)
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	defer s.Close()

	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}

	var nome string
	row := s.db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='usuarios'`)
	if err := row.Scan(&nome); err != nil {
		t.Fatalf("tabela usuarios não encontrada: %v", err)
	}

	if nome != "usuarios" {
		t.Errorf("esperava tabela 'usuarios', encontrou %q", nome)
	}
}

func TestCriarUsuario(t *testing.T) {
	caminho := t.TempDir() + "/teste.db"

	s, err := Open(caminho)
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	defer s.Close()

	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}

	if err := s.CriarUsuario(ctx, "diogo", "hash-fake", true); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}

	t.Run("username duplicado retorna erro", func(t *testing.T) {
		err := s.CriarUsuario(ctx, "diogo", "outro-hash", false)
		if err == nil {
			t.Fatal("esperava erro ao criar username duplicado, mas não houve erro")
		}
	})
}

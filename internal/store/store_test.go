package store

import (
	"context"
	"errors"
	"testing"
	"time"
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

func TestBuscarPorUsername(t *testing.T) {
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

	t.Run("usuario existente", func(t *testing.T) {
		u, err := s.BuscarPorUsername(ctx, "diogo")
		if err != nil {
			t.Fatalf("buscar usuario: %v", err)
		}
		if u.Username != "diogo" || !u.Admin {
			t.Errorf("dados incorretos: %+v", u)
		}
	})

	t.Run("usuario inexistente", func(t *testing.T) {
		_, err := s.BuscarPorUsername(ctx, "fantasma")
		if !errors.Is(err, ErrUsuarioNaoEncontrado) {
			t.Errorf("esperava ErrUsuarioNaoEncontrado, obteve: %v", err)
		}
	})
}

func TestRemoverUsuario(t *testing.T) {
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

	if err := s.CriarUsuario(ctx, "removivel", "hash-fake", false); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}

	t.Run("remove usuario existente", func(t *testing.T) {
		if err := s.RemoverUsuario(ctx, "removivel"); err != nil {
			t.Fatalf("remover usuario: %v", err)
		}

		_, err := s.BuscarPorUsername(ctx, "removivel")
		if !errors.Is(err, ErrUsuarioNaoEncontrado) {
			t.Errorf("esperava que o usuario não existisse mais, obteve: %v", err)
		}
	})

	t.Run("usuario inexistente retorna erro", func(t *testing.T) {
		err := s.RemoverUsuario(ctx, "fantasma")
		if !errors.Is(err, ErrUsuarioNaoEncontrado) {
			t.Errorf("esperava ErrUsuarioNaoEncontrado, obteve: %v", err)
		}
	})
}

func TestSessoes(t *testing.T) {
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

	usuario, err := s.BuscarPorUsername(ctx, "diogo")
	if err != nil {
		t.Fatalf("buscar usuario: %v", err)
	}

	t.Run("sessao valida encontra o usuario", func(t *testing.T) {
		expiraEm := time.Now().Add(7 * 24 * time.Hour)
		if err := s.CriarSessao(ctx, "sessao-valida", usuario.ID, expiraEm); err != nil {
			t.Fatalf("criar sessao: %v", err)
		}

		u, err := s.BuscarUsuarioPorSessao(ctx, "sessao-valida")
		if err != nil {
			t.Fatalf("buscar usuario por sessao: %v", err)
		}
		if u.Username != "diogo" {
			t.Errorf("esperava usuario 'diogo', obteve %q", u.Username)
		}
	})

	t.Run("sessao expirada é inválida", func(t *testing.T) {
		expiraEm := time.Now().Add(-1 * time.Hour)
		if err := s.CriarSessao(ctx, "sessao-expirada", usuario.ID, expiraEm); err != nil {
			t.Fatalf("criar sessao: %v", err)
		}

		_, err := s.BuscarUsuarioPorSessao(ctx, "sessao-expirada")
		if !errors.Is(err, ErrSessaoInvalida) {
			t.Errorf("esperava ErrSessaoInvalida, obteve: %v", err)
		}
	})

	t.Run("sessao inexistente é inválida", func(t *testing.T) {
		_, err := s.BuscarUsuarioPorSessao(ctx, "nunca-existiu")
		if !errors.Is(err, ErrSessaoInvalida) {
			t.Errorf("esperava ErrSessaoInvalida, obteve: %v", err)
		}
	})

	t.Run("remover sessao", func(t *testing.T) {
		expiraEm := time.Now().Add(7 * 24 * time.Hour)
		if err := s.CriarSessao(ctx, "sessao-a-remover", usuario.ID, expiraEm); err != nil {
			t.Fatalf("criar sessao: %v", err)
		}

		if err := s.RemoverSessao(ctx, "sessao-a-remover"); err != nil {
			t.Fatalf("remover sessao: %v", err)
		}

		_, err := s.BuscarUsuarioPorSessao(ctx, "sessao-a-remover")
		if !errors.Is(err, ErrSessaoInvalida) {
			t.Errorf("esperava que a sessao não existisse mais, obteve: %v", err)
		}
	})
}

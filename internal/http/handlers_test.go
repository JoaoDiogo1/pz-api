package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

type clienteFalso struct{}

func (c *clienteFalso) EstadoDaInstancia(ctx context.Context) (string, error) {
	return "running", nil
}

func (c *clienteFalso) Ligar(ctx context.Context) error {
	return nil
}

func (c *clienteFalso) Desligar(ctx context.Context) error {
	return nil
}

func montarHandlersDeTeste(t *testing.T) (*Handlers, *auth.GerenciadorUsuarios) {
	t.Helper()

	caminho := t.TempDir() + "/teste.db"
	s, err := store.Open(caminho)
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}

	usuarios := auth.NewGerenciadorUsuarios(s)
	servidor := server.NewServidor(&clienteFalso{}, &remotoFalso{}, jobs.NewRegistro())
	handlers := NewHandlers(servidor, usuarios)

	return handlers, usuarios
}

func TestRequerAutenticacao(t *testing.T) {
	handlers, usuarios := montarHandlersDeTeste(t)
	ctx := context.Background()

	if err := usuarios.CriarUsuario(ctx, "diogo", "senha123", false); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}

	protegido := handlers.RequerAutenticacao(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("sem cookie retorna 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
		rec := httptest.NewRecorder()

		protegido(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("esperava status 401, obteve %d", rec.Code)
		}
	})

	t.Run("com cookie valido passa e injeta usuario no contexto", func(t *testing.T) {
		sessaoID, err := usuarios.Login(ctx, "diogo", "senha123")
		if err != nil {
			t.Fatalf("login: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
		req.AddCookie(&http.Cookie{Name: nomeCookieSessao, Value: sessaoID})
		rec := httptest.NewRecorder()

		protegido(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("esperava status 200, obteve %d", rec.Code)
		}
	})
}

func TestRequerAdmin(t *testing.T) {
	handlers, usuarios := montarHandlersDeTeste(t)
	ctx := context.Background()

	if err := usuarios.CriarUsuario(ctx, "jogador", "senha123", false); err != nil {
		t.Fatalf("criar usuario comum: %v", err)
	}
	if err := usuarios.CriarUsuario(ctx, "admin", "senha123", true); err != nil {
		t.Fatalf("criar usuario admin: %v", err)
	}

	protegido := handlers.RequerAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("usuario comum recebe 403", func(t *testing.T) {
		sessaoID, err := usuarios.Login(ctx, "jogador", "senha123")
		if err != nil {
			t.Fatalf("login: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
		req.AddCookie(&http.Cookie{Name: nomeCookieSessao, Value: sessaoID})
		rec := httptest.NewRecorder()

		protegido(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Errorf("esperava status 403, obteve %d", rec.Code)
		}
	})

	t.Run("usuario admin passa", func(t *testing.T) {
		sessaoID, err := usuarios.Login(ctx, "admin", "senha123")
		if err != nil {
			t.Fatalf("login: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
		req.AddCookie(&http.Cookie{Name: nomeCookieSessao, Value: sessaoID})
		rec := httptest.NewRecorder()

		protegido(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("esperava status 200, obteve %d", rec.Code)
		}
	})
}

type remotoFalso struct{}

func (r *remotoFalso) Executar(ctx context.Context, comando string) (string, error) {
	return "", nil
}

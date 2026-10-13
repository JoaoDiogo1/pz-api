package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

func TestLoginCookieSecure(t *testing.T) {
	casos := []struct {
		nome       string
		opcoes     []Opcao
		querSecure bool
	}{
		{"padrao sem Secure", nil, false},
		{"ComCookieSeguro(false)", []Opcao{ComCookieSeguro(false)}, false},
		{"ComCookieSeguro(true)", []Opcao{ComCookieSeguro(true)}, true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ctx := context.Background()

			s, err := store.Open(filepath.Join(t.TempDir(), "teste.db"))
			if err != nil {
				t.Fatalf("abrir banco: %v", err)
			}
			t.Cleanup(func() { s.Close() })

			if err := s.CriarTabelas(ctx); err != nil {
				t.Fatalf("criar tabelas: %v", err)
			}

			usuarios := auth.NewGerenciadorUsuarios(s)
			if err := usuarios.CriarUsuario(ctx, "ana", "senha123", false); err != nil {
				t.Fatalf("criar usuário: %v", err)
			}

			h := NewHandlers(nil, usuarios, c.opcoes...)

			corpo := strings.NewReader(`{"username":"ana","senha":"senha123"}`)
			req := httptest.NewRequest(http.MethodPost, "/login", corpo)
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
			}

			var sessao *http.Cookie
			for _, ck := range rec.Result().Cookies() {
				if ck.Name == nomeCookieSessao {
					sessao = ck
				}
			}
			if sessao == nil {
				t.Fatal("login não devolveu o cookie de sessão")
			}

			if sessao.Secure != c.querSecure {
				t.Errorf("Secure = %v, queria %v", sessao.Secure, c.querSecure)
			}
			if !sessao.HttpOnly {
				t.Error("HttpOnly deveria continuar ligado")
			}
			if sessao.SameSite != http.SameSiteLaxMode {
				t.Errorf("SameSite = %v, queria Lax", sessao.SameSite)
			}
		})
	}
}

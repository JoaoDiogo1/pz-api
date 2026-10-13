package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// rotasComUsuarios monta as rotas reais com um banco temporário.
func rotasComUsuarios(t *testing.T) (http.Handler, *auth.GerenciadorUsuarios) {
	t.Helper()

	s, err := store.Open(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}

	usuarios := auth.NewGerenciadorUsuarios(s)
	return NewHandlers(nil, usuarios).Rotas(), usuarios
}

func pedirRota(t *testing.T, rotas http.Handler, metodo, caminho string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	rotas.ServeHTTP(rec, req)
	return rec
}

func TestMeDevolveJSON(t *testing.T) {
	rotas, usuarios := rotasComUsuarios(t)
	cookie := criarSessao(t, usuarios, "ana", true)

	rec := pedirRota(t, rotas, http.MethodGet, "/me", cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
	}
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
		t.Errorf("Content-Type = %q, queria application/json", tipo)
	}

	// Nomes de campo escritos à mão: é o contrato que o painel lê.
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v (%s)", err, rec.Body.String())
	}
	if corpo["username"] != "ana" || corpo["admin"] != true {
		t.Errorf("corpo = %v, queria username ana e admin true", corpo)
	}
}

func TestLogoutEncerraASessao(t *testing.T) {
	rotas, usuarios := rotasComUsuarios(t)
	cookie := criarSessao(t, usuarios, "ana", false)

	rec := pedirRota(t, rotas, http.MethodPost, "/logout", cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusNoContent)
	}

	var apagado *http.Cookie
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == nomeCookieSessao {
			apagado = ck
		}
	}
	if apagado == nil || apagado.MaxAge >= 0 || apagado.Value != "" {
		t.Errorf("cookie de resposta = %+v, queria pz_sessao vazio com MaxAge negativo", apagado)
	}

	// O cookie antigo não pode mais abrir a sessão.
	if rec := pedirRota(t, rotas, http.MethodGet, "/me", cookie); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me depois do logout: status = %d, queria %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestLogoutSemSessaoNaoEErro(t *testing.T) {
	rotas, _ := rotasComUsuarios(t)

	if rec := pedirRota(t, rotas, http.MethodPost, "/logout", nil); rec.Code != http.StatusNoContent {
		t.Errorf("sem cookie: status = %d, queria %d", rec.Code, http.StatusNoContent)
	}

	inventado := &http.Cookie{Name: nomeCookieSessao, Value: "sessao-que-nao-existe"}
	if rec := pedirRota(t, rotas, http.MethodPost, "/logout", inventado); rec.Code != http.StatusNoContent {
		t.Errorf("cookie inválido: status = %d, queria %d", rec.Code, http.StatusNoContent)
	}
}

func TestLogoutSoAceitaPost(t *testing.T) {
	rotas, _ := rotasComUsuarios(t)

	if rec := pedirRota(t, rotas, http.MethodGet, "/logout", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /logout: status = %d, queria %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

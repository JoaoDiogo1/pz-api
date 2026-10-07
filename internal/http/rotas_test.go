package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
)

func criarSessao(t *testing.T, usuarios *auth.GerenciadorUsuarios, username string, admin bool) *http.Cookie {
	t.Helper()

	const senha = "senha-de-teste-123"
	ctx := context.Background()

	if err := usuarios.CriarUsuario(ctx, username, senha, admin); err != nil {
		t.Fatalf("CriarUsuario(%q) erro = %v", username, err)
	}

	sessaoID, err := usuarios.Login(ctx, username, senha)
	if err != nil {
		t.Fatalf("Login(%q) erro = %v", username, err)
	}

	return &http.Cookie{Name: nomeCookieSessao, Value: sessaoID}
}

func TestRotasControleDeAcesso(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rotas := h.Rotas()

	cookies := map[string]*http.Cookie{
		"anonimo": nil,
		"jogador": criarSessao(t, usuarios, "jogador", false),
		"admin":   criarSessao(t, usuarios, "admin", true),
	}

	casos := []struct {
		metodo  string
		caminho string
		quem    string
		status  int
	}{
		{http.MethodPost, "/servidor/ligar", "anonimo", http.StatusUnauthorized},
		{http.MethodPost, "/servidor/ligar", "jogador", http.StatusForbidden},
		{http.MethodPost, "/servidor/ligar", "admin", http.StatusAccepted},

		{http.MethodPost, "/servidor/desligar", "anonimo", http.StatusUnauthorized},
		{http.MethodPost, "/servidor/desligar", "jogador", http.StatusForbidden},
		{http.MethodPost, "/servidor/desligar", "admin", http.StatusAccepted},

		{http.MethodGet, "/jobs/qualquer", "anonimo", http.StatusUnauthorized},
		{http.MethodGet, "/jobs/qualquer", "jogador", http.StatusForbidden},
		{http.MethodGet, "/jobs/qualquer", "admin", http.StatusNotFound},

		{http.MethodGet, "/status", "anonimo", http.StatusUnauthorized},
		{http.MethodGet, "/status", "jogador", http.StatusOK},

		{http.MethodGet, "/me", "anonimo", http.StatusUnauthorized},
		{http.MethodGet, "/me", "jogador", http.StatusOK},

		{http.MethodGet, "/servidor/ligar", "admin", http.StatusMethodNotAllowed},
		{http.MethodPost, "/status", "admin", http.StatusMethodNotAllowed},
		{http.MethodGet, "/login", "anonimo", http.StatusMethodNotAllowed},
		{http.MethodGet, "/nao-existe", "admin", http.StatusNotFound},
	}

	for _, caso := range casos {
		nome := caso.metodo + " " + caso.caminho + " como " + caso.quem
		t.Run(nome, func(t *testing.T) {
			req := httptest.NewRequest(caso.metodo, caso.caminho, nil)
			if cookie := cookies[caso.quem]; cookie != nil {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()

			rotas.ServeHTTP(rec, req)

			if rec.Code != caso.status {
				t.Errorf("status = %d, quer %d", rec.Code, caso.status)
			}
		})
	}
}

func TestFluxoDeJobPelasRotas(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rotas := h.Rotas()
	admin := criarSessao(t, usuarios, "admin", true)

	req := httptest.NewRequest(http.MethodPost, "/servidor/ligar", nil)
	req.AddCookie(admin)
	rec := httptest.NewRecorder()

	rotas.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("ligar: status = %d, quer %d", rec.Code, http.StatusAccepted)
	}
	criado := decodificarJob(t, rec)

	req = httptest.NewRequest(http.MethodGet, "/jobs/"+criado.ID, nil)
	req.AddCookie(admin)
	rec = httptest.NewRecorder()

	rotas.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("consultar: status = %d, quer %d", rec.Code, http.StatusOK)
	}
	consultado := decodificarJob(t, rec)

	if consultado.ID != criado.ID {
		t.Errorf("id consultado = %q, quer %q", consultado.ID, criado.ID)
	}
	if consultado.Tipo != "ligar" {
		t.Errorf("tipo = %q, quer %q", consultado.Tipo, "ligar")
	}
}

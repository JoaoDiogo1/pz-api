package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/limite"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

func rotasComLimite(t *testing.T, maximo int) http.Handler {
	t.Helper()
	s, err := store.Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}
	usuarios := auth.NewGerenciadorUsuarios(s)
	if err := usuarios.CriarUsuario(context.Background(), "diogo", "senha-certa", false); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}
	servidor := server.NewServidor(&clienteFalso{}, &remotoFalso{}, jobs.NewRegistro())
	return NewHandlers(servidor, usuarios, ComLimiteLogin(limite.New(maximo, 15*time.Minute))).Rotas()
}

func tentarLogin(rotas http.Handler, ip, senha string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"diogo","senha":"`+senha+`"}`))
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	rotas.ServeHTTP(rec, req)
	return rec
}

func TestLoginBloqueiaDepoisDeErrarDemais(t *testing.T) {
	rotas := rotasComLimite(t, 3)
	for i := 0; i < 3; i++ {
		if rec := tentarLogin(rotas, "203.0.113.7", "errada"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("tentativa %d: status %d, esperava 401", i+1, rec.Code)
		}
	}

	// Bloqueado: nem a senha certa entra até a janela acabar.
	rec := tentarLogin(rotas, "203.0.113.7", "senha-certa")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, esperava 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "900" {
		t.Errorf("Retry-After = %q, esperava 900", rec.Header().Get("Retry-After"))
	}
	if !strings.Contains(rec.Body.String(), "15 min") {
		t.Errorf("mensagem sem o tempo de espera: %q", rec.Body.String())
	}
	if rec.Header().Get("Set-Cookie") != "" {
		t.Error("bloqueado não pode receber cookie de sessão")
	}

	// Outro IP (outro amigo) continua entrando normalmente.
	if rec := tentarLogin(rotas, "198.51.100.4", "senha-certa"); rec.Code != http.StatusOK {
		t.Fatalf("outro IP: status %d, esperava 200", rec.Code)
	}
}

func TestLoginCertoZeraAsTentativas(t *testing.T) {
	rotas := rotasComLimite(t, 3)
	tentarLogin(rotas, "203.0.113.7", "errada")
	tentarLogin(rotas, "203.0.113.7", "errada")
	if rec := tentarLogin(rotas, "203.0.113.7", "senha-certa"); rec.Code != http.StatusOK {
		t.Fatalf("status %d, esperava 200", rec.Code)
	}
	tentarLogin(rotas, "203.0.113.7", "errada")
	tentarLogin(rotas, "203.0.113.7", "errada")
	if rec := tentarLogin(rotas, "203.0.113.7", "senha-certa"); rec.Code != http.StatusOK {
		t.Fatalf("depois do acerto a contagem devia ter zerado; status %d", rec.Code)
	}
}

func TestLoginCorpoInvalidoNaoConta(t *testing.T) {
	rotas := rotasComLimite(t, 1)
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("{"))
	req.RemoteAddr = "203.0.113.7:40000"
	rotas.ServeHTTP(httptest.NewRecorder(), req)
	if rec := tentarLogin(rotas, "203.0.113.7", "senha-certa"); rec.Code != http.StatusOK {
		t.Fatalf("corpo inválido não é senha errada; status %d", rec.Code)
	}
}

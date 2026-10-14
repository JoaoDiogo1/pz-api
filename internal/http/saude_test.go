package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSaudeSemLogin(t *testing.T) {
	h, _ := montarHandlersDeTeste(t)
	rec := httptest.NewRecorder()
	h.Rotas().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/saude", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria 200 (a rota não exige login)", rec.Code)
	}
	if corpo := strings.TrimSpace(rec.Body.String()); corpo != `{"ok":true}` {
		t.Errorf("corpo = %s, queria {\"ok\":true}", corpo)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q, queria no-store", rec.Header().Get("Cache-Control"))
	}
}

func TestSaudeSoAceitaGET(t *testing.T) {
	h, _ := montarHandlersDeTeste(t)
	rec := httptest.NewRecorder()
	h.Rotas().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/saude", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /saude: status = %d, queria 405", rec.Code)
	}
}

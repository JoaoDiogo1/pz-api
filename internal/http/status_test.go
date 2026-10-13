package http

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestStatusDevolveJSON(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	cookie := criarSessao(t, usuarios, "ana", false)

	rec := pedirRota(t, h.Rotas(), http.MethodGet, "/status", cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
	}
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
		t.Errorf("Content-Type = %q, queria application/json", tipo)
	}

	// montarHandlersDeTeste usa uma instância "running" e um remoto que responde
	// vazio: máquina ligada, jogo não confirmado, ou seja, "carregando".
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v (%s)", err, rec.Body.String())
	}
	if corpo["estado"] != "carregando" {
		t.Errorf("corpo = %v, queria estado carregando", corpo)
	}
}

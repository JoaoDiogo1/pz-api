package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/mundo"
)

type mundoFalso struct{ err error }

func (m mundoFalso) Ler() (mundo.Mundo, error) {
	return mundo.Mundo{Versao: "42.20.3", Mapa: []string{"Muldraugh, KY"}}, m.err
}

func TestMundo(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	jogador := criarSessao(t, usuarios, "jogador", false)

	if rec := pedirAdmin(t, h.Rotas(), "/mundo", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d, esperava 401", rec.Code)
	}
	if rec := pedirAdmin(t, h.Rotas(), "/mundo", jogador); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sem leitor: %d, esperava 503", rec.Code)
	}

	ComMundo(mundoFalso{})(h)
	rec := pedirAdmin(t, h.Rotas(), "/mundo", jogador)
	var m mundo.Mundo
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &m) != nil || m.Versao != "42.20.3" {
		t.Errorf("jogador: status %d, corpo %s", rec.Code, rec.Body)
	}

	ComMundo(mundoFalso{err: errors.New("arquivo sumiu")})(h)
	if rec := pedirAdmin(t, h.Rotas(), "/mundo", jogador); rec.Code != http.StatusInternalServerError {
		t.Errorf("com erro: %d, esperava 500", rec.Code)
	}
}

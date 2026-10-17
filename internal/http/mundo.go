package http

import (
	"log"
	"net/http"

	"github.com/JoaoDiogo1/pz-api/internal/mundo"
)

// LeitorMundo lê versão, mapa, mods e regras do mundo (pacote mundo).
type LeitorMundo interface {
	Ler() (mundo.Mundo, error)
}

// ComMundo liga GET /mundo (qualquer usuário logado).
func ComMundo(l LeitorMundo) Opcao { return func(h *Handlers) { h.mundo = l } }

// Mundo responde o que um amigo precisa saber antes de entrar no jogo.
func (h *Handlers) Mundo(w http.ResponseWriter, r *http.Request) {
	if h.mundo == nil {
		http.Error(w, "informações do mundo não configuradas", http.StatusServiceUnavailable)
		return
	}
	m, err := h.mundo.Ler()
	if err != nil {
		log.Printf("informações do mundo: %v", err)
		http.Error(w, "não deu para ler as informações do mundo", http.StatusInternalServerError)
		return
	}
	responderJSON(w, http.StatusOK, m)
}

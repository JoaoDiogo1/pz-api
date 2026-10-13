package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/JoaoDiogo1/pz-api/internal/presenca"
)

// LeitorPresenca é o que o handler precisa de quem acompanha os jogadores
// online. Fica declarada aqui, onde é usada, para o teste trocar o coletor
// real por um fake sem goroutine nem relógio.
type LeitorPresenca interface {
	Atual() presenca.Foto
}

// ComPresenca liga o handler de jogadores a um leitor de presença.
func ComPresenca(l LeitorPresenca) Opcao {
	return func(h *Handlers) { h.presenca = l }
}

// Jogadores devolve a foto mais recente de quem está online.
func (h *Handlers) Jogadores(w http.ResponseWriter, r *http.Request) {
	if h.presenca == nil {
		http.Error(w, "presença de jogadores não configurada", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(h.presenca.Atual()); err != nil {
		log.Printf("erro ao escrever resposta de /jogadores: %v", err)
	}
}

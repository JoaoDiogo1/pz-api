package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
)

// LeitorEstatisticas é o que o handler precisa do serviço de estatísticas.
// Fica declarada aqui, onde é usada, para o teste trocar o serviço real por
// um fake sem fonte de log nem goroutine.
type LeitorEstatisticas interface {
	Atual() (estatisticas.Relatorio, bool)
}

// ComEstatisticas liga o handler de estatísticas a um leitor.
func ComEstatisticas(l LeitorEstatisticas) Opcao {
	return func(h *Handlers) { h.estatisticas = l }
}

// Estatisticas devolve o último relatório de tempo jogado.
func (h *Handlers) Estatisticas(w http.ResponseWriter, r *http.Request) {
	if h.estatisticas == nil {
		http.Error(w, "estatísticas não configuradas", http.StatusServiceUnavailable)
		return
	}

	relatorio, ok := h.estatisticas.Atual()
	if !ok {
		http.Error(w, "estatísticas ainda não disponíveis", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(relatorio); err != nil {
		log.Printf("erro ao escrever resposta de /estatisticas: %v", err)
	}
}

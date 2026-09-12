package http

import (
	"fmt"
	"net/http"

	"github.com/JoaoDiogo1/pz-api/internal/server"
)

type Handlers struct {
	servidor *server.Servidor
}

func NewHandlers(s *server.Servidor) *Handlers {
	return &Handlers{servidor: s}
}

func (h *Handlers) Status(w http.ResponseWriter, r *http.Request) {
	estado, err := h.servidor.Status(r.Context())
	if err != nil {
		http.Error(w, "erro ao consultar o servidor", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "estado: %s\n", estado)
}

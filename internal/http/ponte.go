package http

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ponte"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// LeitorPonte lê os arquivos do mod PZ API Ponte (pacote ponte).
type LeitorPonte interface {
	Ler() (ponte.Dados, error)
}

// ComPonte liga os dados do mod: abates e condecorações automáticas no
// ranking e GET /personagem (a ficha do próprio personagem).
func ComPonte(l LeitorPonte) Opcao {
	return func(h *Handlers) { h.ponte = l }
}

// Personagem responde a ficha do personagem do próprio usuário (o mesmo nome
// no painel e no jogo, sem diferenciar maiúsculas). Ninguém vê a de outro,
// nem o admin: saúde, roupas e arma na mão entregariam uma emboscada.
func (h *Handlers) Personagem(w http.ResponseWriter, r *http.Request) {
	if h.ponte == nil {
		http.Error(w, "ficha do personagem não configurada (mod PZ API Ponte)", http.StatusServiceUnavailable)
		return
	}
	u, ok := r.Context().Value(chaveUsuario).(*store.Usuario)
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}
	dados, err := h.ponte.Ler()
	if err != nil {
		log.Printf("ler dados do mod: %v", err)
		http.Error(w, "não deu para ler a ficha do personagem", http.StatusInternalServerError)
		return
	}
	resposta := struct {
		Ficha      json.RawMessage `json:"ficha"`
		RecebidaEm *time.Time      `json:"recebida_em,omitempty"`
	}{Ficha: json.RawMessage("null")}
	if ficha, quando, ok := dados.FichaDe(u.Username); ok {
		resposta.Ficha = ficha
		resposta.RecebidaEm = &quando
	}
	responderJSON(w, http.StatusOK, resposta)
}

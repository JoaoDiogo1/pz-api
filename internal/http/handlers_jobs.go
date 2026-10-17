package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type respostaJob struct {
	ID           string    `json:"id"`
	Tipo         string    `json:"tipo"`
	Estado       string    `json:"estado"`
	Mensagem     string    `json:"mensagem"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

func novaRespostaJob(job jobs.Job) respostaJob {
	return respostaJob{
		ID:           job.ID,
		Tipo:         string(job.Tipo),
		Estado:       string(job.Estado),
		Mensagem:     job.Mensagem,
		CriadoEm:     job.CriadoEm,
		AtualizadoEm: job.AtualizadoEm,
	}
}

func responderJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		log.Printf("escrever resposta JSON: %v", err)
	}
}

func (h *Handlers) LigarServidor(w http.ResponseWriter, r *http.Request) {
	job, err := h.servidor.IniciarLigar()
	if err != nil {
		http.Error(w, "erro ao iniciar o job de ligar", http.StatusInternalServerError)
		return
	}
	h.anotar(r, "ligar", "pediu para ligar pelo painel")

	responderJSON(w, http.StatusAccepted, novaRespostaJob(job))
}

func (h *Handlers) DesligarServidor(w http.ResponseWriter, r *http.Request) {
	job, err := h.servidor.IniciarDesligar()
	if err != nil {
		http.Error(w, "erro ao iniciar o job de desligar", http.StatusInternalServerError)
		return
	}
	h.anotar(r, "desligar", "pediu para desligar pelo painel")

	responderJSON(w, http.StatusAccepted, novaRespostaJob(job))
}

func (h *Handlers) ConsultarJob(w http.ResponseWriter, r *http.Request) {
	job, err := h.servidor.BuscarJob(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, jobs.ErrJobNaoEncontrado) {
			http.Error(w, "job não encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, "erro ao buscar o job", http.StatusInternalServerError)
		return
	}

	responderJSON(w, http.StatusOK, novaRespostaJob(job))
}

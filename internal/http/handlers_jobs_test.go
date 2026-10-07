package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

func decodificarJob(t *testing.T, rec *httptest.ResponseRecorder) respostaJob {
	t.Helper()

	var resp respostaJob
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decodificar resposta: %v", err)
	}

	return resp
}

func TestIniciarJobsPorHTTP(t *testing.T) {
	casos := []struct {
		nome    string
		tipo    string
		handler func(*Handlers, http.ResponseWriter, *http.Request)
	}{
		{nome: "ligar", tipo: "ligar", handler: (*Handlers).LigarServidor},
		{nome: "desligar", tipo: "desligar", handler: (*Handlers).DesligarServidor},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			h, _ := montarHandlersDeTeste(t)

			req := httptest.NewRequest(http.MethodPost, "/", nil)
			rec := httptest.NewRecorder()

			caso.handler(h, rec, req)

			if rec.Code != http.StatusAccepted {
				t.Fatalf("status = %d, quer %d", rec.Code, http.StatusAccepted)
			}
			if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
				t.Errorf("Content-Type = %q, quer application/json", tipo)
			}

			resp := decodificarJob(t, rec)
			if resp.ID == "" {
				t.Error("id do job veio vazio")
			}
			if resp.Tipo != caso.tipo {
				t.Errorf("tipo = %q, quer %q", resp.Tipo, caso.tipo)
			}
			if resp.Estado != string(jobs.EstadoPendente) {
				t.Errorf("estado = %q, quer %q", resp.Estado, jobs.EstadoPendente)
			}
		})
	}
}

func TestConsultarJob(t *testing.T) {
	h, _ := montarHandlersDeTeste(t)

	criado, err := h.servidor.IniciarLigar()
	if err != nil {
		t.Fatalf("IniciarLigar() erro = %v", err)
	}

	t.Run("job existente", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("id", criado.ID)
		rec := httptest.NewRecorder()

		h.ConsultarJob(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, quer %d", rec.Code, http.StatusOK)
		}

		resp := decodificarJob(t, rec)
		if resp.ID != criado.ID {
			t.Errorf("id = %q, quer %q", resp.ID, criado.ID)
		}
		if resp.Tipo != "ligar" {
			t.Errorf("tipo = %q, quer %q", resp.Tipo, "ligar")
		}
	})

	t.Run("job inexistente", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("id", "nao-existe")
		rec := httptest.NewRecorder()

		h.ConsultarJob(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, quer %d", rec.Code, http.StatusNotFound)
		}
	})
}

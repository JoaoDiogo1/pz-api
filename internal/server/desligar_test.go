package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type instanciaDesligavel struct {
	*instanciaRoteirizada
	erroDesligar error
	desligou     bool
}

func (i *instanciaDesligavel) Desligar(ctx context.Context) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.desligou = true

	return i.erroDesligar
}

func (i *instanciaDesligavel) foiDesligada() bool {
	i.mu.Lock()
	defer i.mu.Unlock()

	return i.desligou
}

type remotoRoteirizado struct {
	mu              sync.Mutex
	estadoServico   string
	contagens       []string
	contagensFeitas int
	erroContar      error
	erroParar       error
	comandos        []string
}

func (r *remotoRoteirizado) Executar(ctx context.Context, comando string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.comandos = append(r.comandos, comando)

	switch comando {
	case comandoEstadoServico:
		return r.estadoServico, nil
	case comandoPararServico:
		return "", r.erroParar
	case comandoContarBackups:
		if r.erroContar != nil {
			return "", r.erroContar
		}
		if len(r.contagens) == 0 {
			return "", nil
		}

		posicao := r.contagensFeitas
		if posicao >= len(r.contagens) {
			posicao = len(r.contagens) - 1
		}
		r.contagensFeitas++

		return r.contagens[posicao], nil
	default:
		return "", fmt.Errorf("comando inesperado: %q", comando)
	}
}

func (r *remotoRoteirizado) executou(comando string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Contains(r.comandos, comando)
}

func TestIniciarDesligar(t *testing.T) {
	sequenciaNormal := []string{"running", "stopping", "stopped"}

	casos := []struct {
		nome          string
		estados       []string
		estadoServico string
		contagens     []string
		erroContar    error
		erroParar     error
		erroDesligar  error
		estadoFinal   jobs.Estado
		deveDesligar  bool
		deveParar     bool
		mensagemTem   string
	}{
		{
			nome:          "backup confirmado",
			estados:       sequenciaNormal,
			estadoServico: "active\n",
			contagens:     []string{"3\n", "4\n"},
			estadoFinal:   jobs.EstadoConcluido,
			deveDesligar:  true,
			deveParar:     true,
			mensagemTem:   "instância desligada",
		},
		{
			nome:          "backup não confirmado",
			estados:       []string{"running"},
			estadoServico: "active\n",
			contagens:     []string{"3\n", "3\n"},
			estadoFinal:   jobs.EstadoFalhou,
			deveDesligar:  false,
			deveParar:     true,
			mensagemTem:   "backup não confirmado",
		},
		{
			nome:          "serviço já parado",
			estados:       sequenciaNormal,
			estadoServico: "inactive\n",
			estadoFinal:   jobs.EstadoConcluido,
			deveDesligar:  true,
			deveParar:     false,
			mensagemTem:   "instância desligada",
		},
		{
			nome:          "serviço com problema",
			estados:       []string{"running"},
			estadoServico: "failed\n",
			estadoFinal:   jobs.EstadoFalhou,
			deveDesligar:  false,
			deveParar:     false,
			mensagemTem:   "verifique antes de desligar",
		},
		{
			nome:          "log ilegível",
			estados:       []string{"running"},
			estadoServico: "active\n",
			erroContar:    errors.New("log ilegível"),
			estadoFinal:   jobs.EstadoFalhou,
			deveDesligar:  false,
			deveParar:     false,
			mensagemTem:   "contar backups",
		},
		{
			nome:          "erro ao parar o serviço",
			estados:       []string{"running"},
			estadoServico: "active\n",
			contagens:     []string{"3\n"},
			erroParar:     errors.New("tempo esgotado"),
			estadoFinal:   jobs.EstadoFalhou,
			deveDesligar:  false,
			deveParar:     true,
			mensagemTem:   "parar serviço do jogo",
		},
		{
			nome:        "já estava desligada",
			estados:     []string{"stopped"},
			estadoFinal: jobs.EstadoConcluido,
			mensagemTem: "já estava desligada",
		},
		{
			nome:          "erro ao desligar a instância",
			estados:       []string{"running"},
			estadoServico: "inactive\n",
			erroDesligar:  errors.New("sem permissão"),
			estadoFinal:   jobs.EstadoFalhou,
			deveDesligar:  true,
			deveParar:     false,
			mensagemTem:   "desligar instância",
		},
		{
			nome:        "instância ainda ligando",
			estados:     []string{"pending"},
			estadoFinal: jobs.EstadoFalhou,
			mensagemTem: "tente novamente",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			instancia := &instanciaDesligavel{
				instanciaRoteirizada: &instanciaRoteirizada{estados: caso.estados},
				erroDesligar:         caso.erroDesligar,
			}
			remoto := &remotoRoteirizado{
				estadoServico: caso.estadoServico,
				contagens:     caso.contagens,
				erroContar:    caso.erroContar,
				erroParar:     caso.erroParar,
			}
			s := NewServidor(instancia, remoto, jobs.NewRegistro())
			s.intervalo = time.Millisecond

			job, err := s.IniciarDesligar()
			if err != nil {
				t.Fatalf("IniciarDesligar() erro = %v", err)
			}
			if job.Tipo != "desligar" || job.Estado != jobs.EstadoPendente {
				t.Errorf("job devolvido = %+v, quer tipo %q e estado pendente", job, "desligar")
			}

			final := esperarJob(t, s, job.ID)

			if final.Estado != caso.estadoFinal {
				t.Errorf("estado final = %q (%s), quer %q", final.Estado, final.Mensagem, caso.estadoFinal)
			}
			if !strings.Contains(final.Mensagem, caso.mensagemTem) {
				t.Errorf("mensagem = %q, quer algo contendo %q", final.Mensagem, caso.mensagemTem)
			}
			if instancia.foiDesligada() != caso.deveDesligar {
				t.Errorf("Desligar chamado = %v, quer %v", instancia.foiDesligada(), caso.deveDesligar)
			}
			if remoto.executou(comandoPararServico) != caso.deveParar {
				t.Errorf("jogo parado = %v, quer %v", remoto.executou(comandoPararServico), caso.deveParar)
			}
		})
	}
}

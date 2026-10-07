package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type instanciaRoteirizada struct {
	mu        sync.Mutex
	estados   []string
	consultas int
	erroLigar error
	ligou     bool
}

func (i *instanciaRoteirizada) EstadoDaInstancia(ctx context.Context) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	posicao := i.consultas
	if posicao >= len(i.estados) {
		posicao = len(i.estados) - 1
	}
	i.consultas++

	return i.estados[posicao], nil
}

func (i *instanciaRoteirizada) Ligar(ctx context.Context) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.ligou = true

	return i.erroLigar
}

func (i *instanciaRoteirizada) Desligar(ctx context.Context) error {
	return nil
}

func (i *instanciaRoteirizada) foiLigada() bool {
	i.mu.Lock()
	defer i.mu.Unlock()

	return i.ligou
}

func esperarJob(t *testing.T, s *Servidor, id string) jobs.Job {
	t.Helper()

	limite := time.Now().Add(2 * time.Second)
	for time.Now().Before(limite) {
		job, err := s.BuscarJob(id)
		if err != nil {
			t.Fatalf("BuscarJob(%q) erro = %v", id, err)
		}
		if job.Estado == jobs.EstadoConcluido || job.Estado == jobs.EstadoFalhou {
			return job
		}
		time.Sleep(time.Millisecond)
	}

	t.Fatalf("job %q não terminou a tempo", id)

	return jobs.Job{}
}

func TestIniciarLigar(t *testing.T) {
	casos := []struct {
		nome            string
		estados         []string
		erroLigar       error
		remoto          *remotoDoJogo
		estadoFinal     jobs.Estado
		deveLigar       bool
		deveIniciarJogo bool
		mensagemTem     string
	}{
		{
			nome:    "estava desligada",
			estados: []string{"stopped", "pending", "running"},
			remoto: &remotoDoJogo{
				falhasAgente:  1,
				estadoServico: "inactive\n",
				iniciouApos:   1,
				luaNetApos:    2,
			},
			estadoFinal:     jobs.EstadoConcluido,
			deveLigar:       true,
			deveIniciarJogo: true,
			mensagemTem:     "servidor pronto para jogar",
		},
		{
			nome:            "já estava ligada e o jogo rodando",
			estados:         []string{"running"},
			remoto:          &remotoDoJogo{estadoServico: "active\n"},
			estadoFinal:     jobs.EstadoConcluido,
			deveLigar:       false,
			deveIniciarJogo: false,
			mensagemTem:     "servidor pronto para jogar",
		},
		{
			nome:            "já estava ligada mas o jogo parado",
			estados:         []string{"running"},
			remoto:          &remotoDoJogo{estadoServico: "inactive\n"},
			estadoFinal:     jobs.EstadoConcluido,
			deveLigar:       false,
			deveIniciarJogo: true,
			mensagemTem:     "servidor pronto para jogar",
		},
		{
			nome:            "já estava ligando",
			estados:         []string{"pending", "pending", "running"},
			remoto:          &remotoDoJogo{estadoServico: "inactive\n"},
			estadoFinal:     jobs.EstadoConcluido,
			deveLigar:       false,
			deveIniciarJogo: true,
			mensagemTem:     "servidor pronto para jogar",
		},
		{
			nome:        "erro ao ligar",
			estados:     []string{"stopped"},
			erroLigar:   errors.New("sem permissão"),
			remoto:      &remotoDoJogo{},
			estadoFinal: jobs.EstadoFalhou,
			deveLigar:   true,
			mensagemTem: "sem permissão",
		},
		{
			nome:        "ainda desligando",
			estados:     []string{"stopping"},
			remoto:      &remotoDoJogo{},
			estadoFinal: jobs.EstadoFalhou,
			deveLigar:   false,
			mensagemTem: "tente novamente",
		},
		{
			nome:    "instância ligou mas o jogo não iniciou",
			estados: []string{"stopped", "running"},
			remoto: &remotoDoJogo{
				estadoServico: "inactive\n",
				erroIniciar:   errors.New("unidade mascarada"),
			},
			estadoFinal:     jobs.EstadoFalhou,
			deveLigar:       true,
			deveIniciarJogo: true,
			mensagemTem:     "iniciar serviço do jogo",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			instancia := &instanciaRoteirizada{
				estados:   caso.estados,
				erroLigar: caso.erroLigar,
			}
			s := NewServidor(instancia, caso.remoto, jobs.NewRegistro())
			s.intervalo = time.Millisecond

			job, err := s.IniciarLigar()
			if err != nil {
				t.Fatalf("IniciarLigar() erro = %v", err)
			}
			if job.Tipo != "ligar" || job.Estado != jobs.EstadoPendente {
				t.Errorf("job devolvido = %+v, quer tipo %q e estado pendente", job, "ligar")
			}

			final := esperarJob(t, s, job.ID)

			if final.Estado != caso.estadoFinal {
				t.Errorf("estado final = %q (%s), quer %q", final.Estado, final.Mensagem, caso.estadoFinal)
			}
			if !strings.Contains(final.Mensagem, caso.mensagemTem) {
				t.Errorf("mensagem = %q, quer algo contendo %q", final.Mensagem, caso.mensagemTem)
			}
			if instancia.foiLigada() != caso.deveLigar {
				t.Errorf("Ligar chamado = %v, quer %v", instancia.foiLigada(), caso.deveLigar)
			}
			if caso.remoto.executou(comandoIniciarServico) != caso.deveIniciarJogo {
				t.Errorf("jogo iniciado = %v, quer %v", caso.remoto.executou(comandoIniciarServico), caso.deveIniciarJogo)
			}
		})
	}
}

package server

import (
	"context"
	"fmt"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type Estado string

const (
	EstadoDesligado    Estado = "desligado"
	EstadoLigando      Estado = "ligando"
	EstadoCarregando   Estado = "carregando"
	EstadoPronto       Estado = "pronto"
	EstadoDesligando   Estado = "desligando"
	EstadoDesconhecido Estado = "desconhecido"
)

type ClienteInstancia interface {
	EstadoDaInstancia(ctx context.Context) (string, error)
	Ligar(ctx context.Context) error
	Desligar(ctx context.Context) error
}

type ExecutorRemoto interface {
	Executar(ctx context.Context, comando string) (string, error)
}

type Servidor struct {
	instancia ClienteInstancia
	remoto    ExecutorRemoto
	registro  *jobs.Registro
}

func NewServidor(instancia ClienteInstancia, remoto ExecutorRemoto, registro *jobs.Registro) *Servidor {
	return &Servidor{
		instancia: instancia,
		remoto:    remoto,
		registro:  registro,
	}
}

func (s *Servidor) BuscarJob(id string) (jobs.Job, error) {
	return s.registro.Buscar(id)
}

func (s *Servidor) Status(ctx context.Context) (Estado, error) {
	bruto, err := s.instancia.EstadoDaInstancia(ctx)
	if err != nil {
		return EstadoDesconhecido, fmt.Errorf("obter estado da instância: %w", err)
	}

	return traduzirEstado(bruto), nil
}

func traduzirEstado(bruto string) Estado {
	switch bruto {
	case "stopped", "stopping", "terminated":
		return EstadoDesligado
	case "pending":
		return EstadoLigando
	case "running":
		return EstadoCarregando
	default:
		return EstadoDesconhecido
	}
}

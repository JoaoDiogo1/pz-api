package server

import (
	"context"
	"fmt"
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

type Servidor struct {
	instancia ClienteInstancia
}

func NewServidor(instancia ClienteInstancia) *Servidor {
	return &Servidor{instancia: instancia}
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

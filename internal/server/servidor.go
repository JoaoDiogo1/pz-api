package server

import (
	"context"
	"fmt"
	"log"
	"time"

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

const (
	intervaloPadrao  = 5 * time.Second
	tempoMaximoLigar = 15 * time.Minute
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
	intervalo time.Duration
}

func NewServidor(instancia ClienteInstancia, remoto ExecutorRemoto, registro *jobs.Registro) *Servidor {
	return &Servidor{
		instancia: instancia,
		remoto:    remoto,
		registro:  registro,
		intervalo: intervaloPadrao,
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

func (s *Servidor) IniciarLigar() (jobs.Job, error) {
	job, err := s.registro.Criar("ligar")
	if err != nil {
		return jobs.Job{}, fmt.Errorf("criar job de ligar: %w", err)
	}

	go s.executarLigar(job.ID)

	return job, nil
}

func (s *Servidor) executarLigar(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), tempoMaximoLigar)
	defer cancel()

	s.atualizarJob(id, jobs.EstadoExecutando, "verificando estado da instância")

	bruto, err := s.instancia.EstadoDaInstancia(ctx)
	if err != nil {
		s.atualizarJob(id, jobs.EstadoFalhou, fmt.Sprintf("verificar estado: %v", err))
		return
	}

	switch bruto {
	case "running":
		// instância já ligada, segue para conferir o jogo
	case "pending":
		// já está ligando, só falta esperar
	case "stopped":
		s.atualizarJob(id, jobs.EstadoExecutando, "ligando a instância")
		if err := s.instancia.Ligar(ctx); err != nil {
			s.atualizarJob(id, jobs.EstadoFalhou, fmt.Sprintf("ligar instância: %v", err))
			return
		}
	default:
		s.atualizarJob(id, jobs.EstadoFalhou, fmt.Sprintf("instância em estado %q, tente novamente em instantes", bruto))
		return
	}

	if bruto != "running" {
		s.atualizarJob(id, jobs.EstadoExecutando, "aguardando a instância ficar ativa")
		if err := s.esperarInstancia(ctx, "running"); err != nil {
			s.atualizarJob(id, jobs.EstadoFalhou, err.Error())
			return
		}
	}

	if err := s.iniciarJogo(ctx, id); err != nil {
		s.atualizarJob(id, jobs.EstadoFalhou, err.Error())
		return
	}

	s.atualizarJob(id, jobs.EstadoConcluido, "servidor pronto para jogar")
}

func (s *Servidor) esperarInstancia(ctx context.Context, desejado string) error {
	for {
		bruto, err := s.instancia.EstadoDaInstancia(ctx)
		if err != nil {
			return fmt.Errorf("consultar estado: %w", err)
		}
		if bruto == desejado {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("esperar estado %q: %w", desejado, ctx.Err())
		case <-time.After(s.intervalo):
		}
	}
}

func (s *Servidor) atualizarJob(id string, estado jobs.Estado, mensagem string) {
	if err := s.registro.Atualizar(id, estado, mensagem); err != nil {
		log.Printf("atualizar job %s: %v", id, err)
	}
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

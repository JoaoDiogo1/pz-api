package server

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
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

	// Por quanto tempo o Status confia que o jogo continua pronto antes de
	// perguntar de novo ao servidor (cada pergunta é um comando pelo SSM).
	validadeJogoPronto = 30 * time.Second
)

type ClienteInstancia interface {
	EstadoDaInstancia(ctx context.Context) (string, error)
	Ligar(ctx context.Context) error
	Desligar(ctx context.Context) error
}

type ExecutorRemoto interface {
	Executar(ctx context.Context, comando string) (string, error)
}

// Anotador recebe os eventos importantes dos jobs (o histórico do painel).
// Opcional: sem ele, nada é anotado.
type Anotador interface {
	Registrar(quem, tipo, detalhe string)
}

type Servidor struct {
	instancia ClienteInstancia
	remoto    ExecutorRemoto
	registro  *jobs.Registro
	intervalo time.Duration
	agora     func() time.Time

	muJogo    sync.Mutex
	prontoAte time.Time // até quando confiar que o jogo está pronto

	anotador Anotador // opcional
}

// AnotarEventosEm liga o histórico: jogo pronto, backup confirmado, máquina
// desligando e falhas passam a ser anotados.
func (s *Servidor) AnotarEventosEm(a Anotador) { s.anotador = a }

func (s *Servidor) anotar(quem, tipo, detalhe string) {
	if s.anotador != nil {
		s.anotador.Registrar(quem, tipo, detalhe)
	}
}

func NewServidor(instancia ClienteInstancia, remoto ExecutorRemoto, registro *jobs.Registro) *Servidor {
	return &Servidor{
		instancia: instancia,
		remoto:    remoto,
		registro:  registro,
		intervalo: intervaloPadrao,
		agora:     time.Now,
	}
}

func (s *Servidor) BuscarJob(id string) (jobs.Job, error) {
	return s.registro.Buscar(id)
}

// Status combina o estado da máquina com o do jogo: com a máquina ligada, só
// responde "pronto" quando o serviço está ativo e o log tem as duas provas de
// que o mundo terminou de carregar.
func (s *Servidor) Status(ctx context.Context) (Estado, error) {
	bruto, err := s.instancia.EstadoDaInstancia(ctx)
	if err != nil {
		return EstadoDesconhecido, fmt.Errorf("obter estado da instância: %w", err)
	}

	estado := traduzirEstado(bruto)
	if estado != EstadoCarregando {
		s.esquecerJogoPronto()
		return estado, nil
	}

	if s.jogoPronto(ctx) {
		return EstadoPronto, nil
	}
	return EstadoCarregando, nil
}

// jogoPronto pergunta ao servidor se o jogo terminou de carregar. Uma resposta
// "pronto" vale por validadeJogoPronto, para o painel poder consultar o status
// com frequência sem disparar comandos pelo SSM a cada vez. Qualquer erro na
// consulta conta como "ainda não pronto": logo depois de ligar, o agente SSM
// pode nem ter subido.
func (s *Servidor) jogoPronto(ctx context.Context) bool {
	s.muJogo.Lock()
	confiavel := s.agora().Before(s.prontoAte)
	s.muJogo.Unlock()
	if confiavel {
		return true
	}

	saida, err := s.remoto.Executar(ctx, comandoEstadoServico)
	if err != nil || strings.TrimSpace(saida) != "active" {
		return false
	}
	for _, marcador := range []string{marcadorServidorIniciou, marcadorLuaNetPronto} {
		n, err := s.contarNoLog(ctx, marcador)
		if err != nil || n == 0 {
			return false
		}
	}

	s.muJogo.Lock()
	s.prontoAte = s.agora().Add(validadeJogoPronto)
	s.muJogo.Unlock()
	return true
}

func (s *Servidor) esquecerJogoPronto() {
	s.muJogo.Lock()
	s.prontoAte = time.Time{}
	s.muJogo.Unlock()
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
	s.anotar("API", "pronto", "servidor pronto para jogar")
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
	if estado == jobs.EstadoFalhou {
		tipo := "job"
		if job, err := s.registro.Buscar(id); err == nil {
			tipo = string(job.Tipo)
		}
		s.anotar("API", "falha", tipo+" falhou: "+mensagem)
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

package server

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

// Comandos fixos executados no servidor via SSM. Nunca montar estes
// textos com dados vindos de um cliente HTTP.
const (
	comandoTesteSSM       = "echo pronto"
	comandoIniciarServico = "systemctl start zomboid.service"

	// AJUSTAR: frases que o jogo escreve no log ao terminar de carregar.
	marcadorServidorIniciou = "SERVER STARTED"
	marcadorLuaNetPronto    = "LuaNet: Initialization [DONE]"
)

// comandoContarNoLog conta as linhas com o marcador escritas desde que o
// serviço do jogo entrou em execução (ignora logs de execuções antigas).
func comandoContarNoLog(marcador string) string {
	return `journalctl -u zomboid.service --since "$(systemctl show -p ActiveEnterTimestamp --value zomboid.service)" --no-pager 2>/dev/null | grep -cF '` + marcador + `' || true`
}

func (s *Servidor) iniciarJogo(ctx context.Context, id string) error {
	s.atualizarJob(id, jobs.EstadoExecutando, "aguardando o agente SSM da instância")
	if err := s.esperarAgenteSSM(ctx); err != nil {
		return err
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "verificando o servidor do jogo")

	saida, err := s.remoto.Executar(ctx, comandoEstadoServico)
	if err != nil {
		return fmt.Errorf("consultar serviço do jogo: %w", err)
	}

	estado := strings.TrimSpace(saida)
	switch estado {
	case "active", "activating":
		// o jogo já está rodando ou subindo, só falta conferir as provas
	case "inactive", "failed":
		s.atualizarJob(id, jobs.EstadoExecutando, "iniciando o servidor do jogo")
		if _, err := s.remoto.Executar(ctx, comandoIniciarServico); err != nil {
			return fmt.Errorf("iniciar serviço do jogo: %w", err)
		}
	default:
		return fmt.Errorf("serviço do jogo em estado %q, tente novamente em instantes", estado)
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "aguardando o jogo carregar")

	return s.esperarJogoPronto(ctx)
}

func (s *Servidor) esperarAgenteSSM(ctx context.Context) error {
	var ultimoErro error

	for {
		_, err := s.remoto.Executar(ctx, comandoTesteSSM)
		if err == nil {
			return nil
		}
		ultimoErro = err

		select {
		case <-ctx.Done():
			return fmt.Errorf("esperar agente SSM: %w (último erro: %v)", ctx.Err(), ultimoErro)
		case <-time.After(s.intervalo):
		}
	}
}

func (s *Servidor) esperarJogoPronto(ctx context.Context) error {
	for {
		iniciou, err := s.contarNoLog(ctx, marcadorServidorIniciou)
		if err != nil {
			return err
		}

		luaNet, err := s.contarNoLog(ctx, marcadorLuaNetPronto)
		if err != nil {
			return err
		}

		if iniciou > 0 && luaNet > 0 {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("esperar o jogo carregar: %w", ctx.Err())
		case <-time.After(s.intervalo):
		}
	}
}

func (s *Servidor) contarNoLog(ctx context.Context, marcador string) (int, error) {
	saida, err := s.remoto.Executar(ctx, comandoContarNoLog(marcador))
	if err != nil {
		return 0, fmt.Errorf("consultar log do jogo: %w", err)
	}

	texto := strings.TrimSpace(saida)
	if texto == "" {
		return 0, nil
	}

	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("resposta inesperada ao consultar log do jogo %q: %w", texto, err)
	}

	return n, nil
}

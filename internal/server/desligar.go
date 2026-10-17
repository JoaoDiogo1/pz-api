package server

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

const tempoMaximoDesligar = 25 * time.Minute

// Comandos fixos executados no servidor via SSM. Nunca montar estes
// textos com dados vindos de um cliente HTTP.
const (
	arquivoLogBackup = "/var/log/pz-backup.log"

	// AJUSTAR: frase que o pz-backup.sh escreve quando o backup termina bem.
	marcadorBackupOK = "Backup concluido com sucesso"

	comandoEstadoServico = "systemctl is-active zomboid.service || true"
	comandoPararServico  = "systemctl stop zomboid.service"
	comandoContarBackups = "grep -cF '" + marcadorBackupOK + "' " + arquivoLogBackup + " 2>/dev/null || true"
)

func (s *Servidor) IniciarDesligar() (jobs.Job, error) {
	job, err := s.registro.Criar("desligar")
	if err != nil {
		return jobs.Job{}, fmt.Errorf("criar job de desligar: %w", err)
	}

	// O jogo vai parar: o Status não pode mais confiar no "pronto" guardado.
	s.esquecerJogoPronto()

	go s.executarDesligar(job.ID)

	return job, nil
}

func (s *Servidor) executarDesligar(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), tempoMaximoDesligar)
	defer cancel()

	falhar := func(mensagem string) {
		s.atualizarJob(id, jobs.EstadoFalhou, mensagem)
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "verificando estado da instância")

	bruto, err := s.instancia.EstadoDaInstancia(ctx)
	if err != nil {
		falhar(fmt.Sprintf("verificar estado: %v", err))
		return
	}

	switch bruto {
	case "stopped":
		s.atualizarJob(id, jobs.EstadoConcluido, "instância já estava desligada")
		return
	case "stopping":
		s.atualizarJob(id, jobs.EstadoExecutando, "instância já está desligando, aguardando")
		if err := s.esperarInstancia(ctx, "stopped"); err != nil {
			falhar(err.Error())
			return
		}
		s.atualizarJob(id, jobs.EstadoConcluido, "instância desligada")
		return
	case "running":
		// segue para parar o jogo com backup
	default:
		falhar(fmt.Sprintf("instância em estado %q, tente novamente em instantes", bruto))
		return
	}

	if err := s.pararJogoComBackup(ctx, id); err != nil {
		falhar(err.Error())
		return
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "desligando a instância")
	s.anotar("API", "desligar", "backup confirmado; desligando a máquina")
	if err := s.instancia.Desligar(ctx); err != nil {
		falhar(fmt.Sprintf("desligar instância: %v", err))
		return
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "aguardando a instância desligar")
	if err := s.esperarInstancia(ctx, "stopped"); err != nil {
		falhar(err.Error())
		return
	}

	s.atualizarJob(id, jobs.EstadoConcluido, "instância desligada")
}

func (s *Servidor) pararJogoComBackup(ctx context.Context, id string) error {
	s.atualizarJob(id, jobs.EstadoExecutando, "verificando o servidor do jogo")

	saida, err := s.remoto.Executar(ctx, comandoEstadoServico)
	if err != nil {
		return fmt.Errorf("consultar serviço do jogo: %w", err)
	}

	estado := strings.TrimSpace(saida)
	switch estado {
	case "active":
		// segue para parar o serviço
	case "inactive":
		s.atualizarJob(id, jobs.EstadoExecutando, "serviço do jogo já estava parado, sem backup novo a confirmar")
		return nil
	default:
		return fmt.Errorf("serviço do jogo em estado %q, verifique antes de desligar", estado)
	}

	antes, err := s.contarBackups(ctx)
	if err != nil {
		return err
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "parando o servidor do jogo e aguardando o backup")
	if _, err := s.remoto.Executar(ctx, comandoPararServico); err != nil {
		return fmt.Errorf("parar serviço do jogo: %w", err)
	}

	depois, err := s.contarBackups(ctx)
	if err != nil {
		return err
	}
	if depois <= antes {
		return errors.New("backup não confirmado no log, instância mantida ligada para investigação")
	}

	s.atualizarJob(id, jobs.EstadoExecutando, "backup confirmado")
	s.anotar("pz-backup.sh", "backup", fmt.Sprintf("backup confirmado no log (%d no total)", depois))

	return nil
}

func (s *Servidor) contarBackups(ctx context.Context) (int, error) {
	saida, err := s.remoto.Executar(ctx, comandoContarBackups)
	if err != nil {
		return 0, fmt.Errorf("contar backups no log: %w", err)
	}

	texto := strings.TrimSpace(saida)
	if texto == "" {
		return 0, nil
	}

	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("resposta inesperada ao contar backups %q: %w", texto, err)
	}

	return n, nil
}

package demo_test

import (
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/demo"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/server"
)

// esperarJob consulta o job até ele terminar (ou o prazo acabar).
func esperarJob(t *testing.T, s *server.Servidor, id string, prazo time.Duration) jobs.Job {
	t.Helper()
	limite := time.Now().Add(prazo)
	for {
		job, err := s.BuscarJob(id)
		if err != nil {
			t.Fatalf("BuscarJob: %v", err)
		}
		if job.Estado == jobs.EstadoConcluido || job.Estado == jobs.EstadoFalhou {
			return job
		}
		if time.Now().After(limite) {
			t.Fatalf("job %s não terminou em %s (último: %s, %q)", id, prazo, job.Estado, job.Mensagem)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestServidorRealComDemo liga e desliga o Servidor de verdade usando as peças
// de demonstração. Demora uns 15 s porque o Servidor consulta a cada 5 s.
func TestServidorRealComDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração lento (go test -short pula)")
	}

	instancia := demo.NewInstancia(50 * time.Millisecond)
	remoto := demo.NewRemoto(instancia, 50*time.Millisecond, 50*time.Millisecond)
	s := server.NewServidor(instancia, remoto, jobs.NewRegistro())

	ligar, err := s.IniciarLigar()
	if err != nil {
		t.Fatalf("IniciarLigar: %v", err)
	}
	if job := esperarJob(t, s, ligar.ID, 30*time.Second); job.Estado != jobs.EstadoConcluido {
		t.Fatalf("ligar terminou em %s: %q", job.Estado, job.Mensagem)
	}

	desligar, err := s.IniciarDesligar()
	if err != nil {
		t.Fatalf("IniciarDesligar: %v", err)
	}
	job := esperarJob(t, s, desligar.ID, 30*time.Second)
	if job.Estado != jobs.EstadoConcluido || job.Mensagem != "instância desligada" {
		t.Fatalf("desligar terminou em %s: %q", job.Estado, job.Mensagem)
	}
}

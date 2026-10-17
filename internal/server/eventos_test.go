package server

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type anotadorFalso struct {
	mu     sync.Mutex
	linhas []string
}

func (a *anotadorFalso) Registrar(quem, tipo, detalhe string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.linhas = append(a.linhas, quem+"|"+tipo+"|"+detalhe)
}

func (a *anotadorFalso) todas() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return strings.Join(a.linhas, "\n")
}

func TestDesligarComBackupAnotaBackupEDesligar(t *testing.T) {
	instancia := &instanciaDesligavel{instanciaRoteirizada: &instanciaRoteirizada{estados: []string{"running", "stopping", "stopped"}}}
	remoto := &remotoRoteirizado{estadoServico: "active\n", contagens: []string{"3\n", "4\n"}}
	s := NewServidor(instancia, remoto, jobs.NewRegistro())
	s.intervalo = time.Millisecond
	a := &anotadorFalso{}
	s.AnotarEventosEm(a)

	job, _ := s.IniciarDesligar()
	esperarJob(t, s, job.ID)

	todas := a.todas()
	if !strings.Contains(todas, "pz-backup.sh|backup|backup confirmado no log (4 no total)") {
		t.Errorf("faltou o backup:\n%s", todas)
	}
	if !strings.Contains(todas, "API|desligar|backup confirmado; desligando a máquina") {
		t.Errorf("faltou o desligar:\n%s", todas)
	}
	if strings.Contains(todas, "falha") {
		t.Errorf("anotou falha num desligar que deu certo:\n%s", todas)
	}
}

func TestFalhaDoJobEAnotadaComOTipo(t *testing.T) {
	instancia := &instanciaDesligavel{instanciaRoteirizada: &instanciaRoteirizada{estados: []string{"running"}}}
	remoto := &remotoRoteirizado{estadoServico: "active\n", contagens: []string{"3\n", "3\n"}}
	s := NewServidor(instancia, remoto, jobs.NewRegistro())
	s.intervalo = time.Millisecond
	a := &anotadorFalso{}
	s.AnotarEventosEm(a)

	job, _ := s.IniciarDesligar()
	esperarJob(t, s, job.ID)

	if todas := a.todas(); !strings.Contains(todas, "API|falha|desligar falhou: backup não confirmado") {
		t.Errorf("faltou a falha:\n%s", todas)
	}
}

func TestSemAnotadorNaoQuebra(t *testing.T) {
	instancia := &instanciaDesligavel{instanciaRoteirizada: &instanciaRoteirizada{estados: []string{"pending"}}}
	s := NewServidor(instancia, &remotoRoteirizado{}, jobs.NewRegistro())
	s.intervalo = time.Millisecond
	job, _ := s.IniciarDesligar()
	if final := esperarJob(t, s, job.ID); final.Estado != jobs.EstadoFalhou {
		t.Errorf("estado = %s", final.Estado)
	}
}

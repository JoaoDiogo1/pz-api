package jobs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrJobNaoEncontrado = errors.New("job não encontrado")

type Estado string

const (
	EstadoPendente   Estado = "pendente"
	EstadoExecutando Estado = "executando"
	EstadoConcluido  Estado = "concluido"
	EstadoFalhou     Estado = "falhou"
)

type Job struct {
	ID           string
	Tipo         string
	Estado       Estado
	Mensagem     string
	CriadoEm     time.Time
	AtualizadoEm time.Time
}

type Registro struct {
	mu   sync.Mutex
	jobs map[string]Job
}

func NewRegistro() *Registro {
	return &Registro{jobs: make(map[string]Job)}
}

func gerarID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("gerar id do job: %w", err)
	}

	return hex.EncodeToString(bytes), nil
}

func (r *Registro) Criar(tipo string) (Job, error) {
	id, err := gerarID()
	if err != nil {
		return Job{}, err
	}

	agora := time.Now()
	job := Job{
		ID:           id,
		Tipo:         tipo,
		Estado:       EstadoPendente,
		CriadoEm:     agora,
		AtualizadoEm: agora,
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[id] = job

	return job, nil
}

func (r *Registro) Atualizar(id string, estado Estado, mensagem string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	job, ok := r.jobs[id]
	if !ok {
		return ErrJobNaoEncontrado
	}

	job.Estado = estado
	job.Mensagem = mensagem
	job.AtualizadoEm = time.Now()
	r.jobs[id] = job

	return nil
}

func (r *Registro) Buscar(id string) (Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	job, ok := r.jobs[id]
	if !ok {
		return Job{}, ErrJobNaoEncontrado
	}

	return job, nil
}

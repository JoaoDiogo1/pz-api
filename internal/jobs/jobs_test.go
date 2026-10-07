package jobs

import (
	"errors"
	"sync"
	"testing"
)

func TestCriar(t *testing.T) {
	r := NewRegistro()

	t.Run("job nasce pendente com id e tipo", func(t *testing.T) {
		job, err := r.Criar("ligar")
		if err != nil {
			t.Fatalf("Criar() erro inesperado: %v", err)
		}

		if job.ID == "" {
			t.Error("ID do job está vazio")
		}
		if job.Tipo != "ligar" {
			t.Errorf("Tipo = %q, esperado %q", job.Tipo, "ligar")
		}
		if job.Estado != EstadoPendente {
			t.Errorf("Estado = %q, esperado %q", job.Estado, EstadoPendente)
		}
	})

	t.Run("ids são diferentes entre jobs", func(t *testing.T) {
		a, err := r.Criar("ligar")
		if err != nil {
			t.Fatalf("Criar() erro inesperado: %v", err)
		}
		b, err := r.Criar("ligar")
		if err != nil {
			t.Fatalf("Criar() erro inesperado: %v", err)
		}

		if a.ID == b.ID {
			t.Error("dois jobs receberam o mesmo ID")
		}
	})
}

func TestBuscar(t *testing.T) {
	r := NewRegistro()
	criado, err := r.Criar("desligar")
	if err != nil {
		t.Fatalf("Criar() erro inesperado: %v", err)
	}

	t.Run("job existente", func(t *testing.T) {
		job, err := r.Buscar(criado.ID)
		if err != nil {
			t.Fatalf("Buscar() erro inesperado: %v", err)
		}
		if job.ID != criado.ID {
			t.Errorf("ID = %q, esperado %q", job.ID, criado.ID)
		}
	})

	t.Run("job inexistente", func(t *testing.T) {
		_, err := r.Buscar("nao-existe")
		if !errors.Is(err, ErrJobNaoEncontrado) {
			t.Errorf("erro = %v, esperado ErrJobNaoEncontrado", err)
		}
	})
}

func TestAtualizar(t *testing.T) {
	r := NewRegistro()
	criado, err := r.Criar("ligar")
	if err != nil {
		t.Fatalf("Criar() erro inesperado: %v", err)
	}

	t.Run("muda estado e mensagem", func(t *testing.T) {
		if err := r.Atualizar(criado.ID, EstadoFalhou, "instância não respondeu"); err != nil {
			t.Fatalf("Atualizar() erro inesperado: %v", err)
		}

		job, err := r.Buscar(criado.ID)
		if err != nil {
			t.Fatalf("Buscar() erro inesperado: %v", err)
		}
		if job.Estado != EstadoFalhou {
			t.Errorf("Estado = %q, esperado %q", job.Estado, EstadoFalhou)
		}
		if job.Mensagem != "instância não respondeu" {
			t.Errorf("Mensagem = %q, esperada a mensagem de erro", job.Mensagem)
		}
		if job.AtualizadoEm.Before(criado.CriadoEm) {
			t.Error("AtualizadoEm é anterior a CriadoEm")
		}
	})

	t.Run("job inexistente", func(t *testing.T) {
		err := r.Atualizar("nao-existe", EstadoConcluido, "")
		if !errors.Is(err, ErrJobNaoEncontrado) {
			t.Errorf("erro = %v, esperado ErrJobNaoEncontrado", err)
		}
	})
}

func TestUsoConcorrente(t *testing.T) {
	r := NewRegistro()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			job, err := r.Criar("ligar")
			if err != nil {
				t.Errorf("Criar() erro inesperado: %v", err)
				return
			}
			if err := r.Atualizar(job.ID, EstadoExecutando, "em andamento"); err != nil {
				t.Errorf("Atualizar() erro inesperado: %v", err)
			}
			if _, err := r.Buscar(job.ID); err != nil {
				t.Errorf("Buscar() erro inesperado: %v", err)
			}
		}()
	}

	wg.Wait()
}

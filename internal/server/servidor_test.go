package server

import (
	"context"
	"errors"
	"testing"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type clienteFalso struct {
	estado string
	erro   error

	erroLigar       error
	erroDesligar    error
	ligarChamado    bool
	desligarChamado bool
}

func (c *clienteFalso) EstadoDaInstancia(ctx context.Context) (string, error) {
	return c.estado, c.erro
}

func (c *clienteFalso) Ligar(ctx context.Context) error {
	c.ligarChamado = true
	return c.erroLigar
}

func (c *clienteFalso) Desligar(ctx context.Context) error {
	c.desligarChamado = true
	return c.erroDesligar
}

func TestStatusTraduzEstados(t *testing.T) {
	casos := []struct {
		nome     string
		bruto    string
		esperado Estado
	}{
		{"instância parada", "stopped", EstadoDesligado},
		{"instância parando", "stopping", EstadoDesligado},
		{"instância subindo", "pending", EstadoLigando},
		{"instância rodando", "running", EstadoCarregando},
		{"estado inesperado", "banana", EstadoDesconhecido},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			s := NewServidor(&clienteFalso{estado: caso.bruto}, &remotoFalso{}, jobs.NewRegistro())

			obtido, err := s.Status(context.Background())
			if err != nil {
				t.Fatalf("não esperava erro, recebi: %v", err)
			}

			if obtido != caso.esperado {
				t.Errorf("esperava %q, obtive %q", caso.esperado, obtido)
			}
		})
	}
}

func TestStatusPropagaErro(t *testing.T) {
	falha := errors.New("falha simulada")
	s := NewServidor(&clienteFalso{erro: falha}, &remotoFalso{}, jobs.NewRegistro())

	obtido, err := s.Status(context.Background())

	if err == nil {
		t.Fatal("esperava um erro, não veio nenhum")
	}

	if !errors.Is(err, falha) {
		t.Errorf("o erro original se perdeu: %v", err)
	}

	if obtido != EstadoDesconhecido {
		t.Errorf("em caso de erro esperava %q, obtive %q", EstadoDesconhecido, obtido)
	}
}

type remotoFalso struct{}

func (r *remotoFalso) Executar(ctx context.Context, comando string) (string, error) {
	return "", nil
}

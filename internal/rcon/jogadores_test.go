package rcon

import (
	"errors"
	"slices"
	"testing"
)

func TestParsearJogadores(t *testing.T) {
	casos := []struct {
		nome  string
		saida string
		want  []string
	}{
		{"nenhum jogador", "Players connected (0):\n", []string{}},
		{"dois jogadores", "Players connected (2):\n-Diogo\n-Amigo\n", []string{"Diogo", "Amigo"}},
		{"quebra de linha do Windows", "Players connected (1):\r\n-Diogo\r\n", []string{"Diogo"}},
		{"espacos e linhas em branco", "\n  Players connected (1):  \n\n  -  Diogo  \n", []string{"Diogo"}},
		{"nome com espaco no meio", "Players connected (1):\n-Joao Silva\n", []string{"Joao Silva"}},
		{"traco sem nome e ignorado", "Players connected (1):\n-\n-Diogo\n", []string{"Diogo"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := ParsearJogadores(c.saida)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if got == nil {
				t.Fatal("a lista não pode ser nil (vira null no JSON)")
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestParsearJogadoresSaidaInesperada(t *testing.T) {
	casos := map[string]string{
		"vazia":               "",
		"so espacos":          "  \n \n",
		"comando invalido":    "Unknown command players",
		"nomes sem cabecalho": "-Diogo\n-Amigo\n",
	}
	for nome, saida := range casos {
		t.Run(nome, func(t *testing.T) {
			got, err := ParsearJogadores(saida)
			if !errors.Is(err, ErrSaidaInesperada) {
				t.Fatalf("err = %v, want ErrSaidaInesperada", err)
			}
			if got != nil {
				t.Errorf("got %q, want nil", got)
			}
		})
	}
}

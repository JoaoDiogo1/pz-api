package main

import (
	"errors"
	"strings"
	"testing"
)

func TestConferirSenhas(t *testing.T) {
	casos := []struct {
		nome     string
		primeira string
		segunda  string
		quer     string
		querErr  error
	}{
		{"iguais", "segredo123", "segredo123", "segredo123", nil},
		{"diferentes", "segredo123", "segredo124", "", errSenhasDiferentes},
		{"vazia", "", "", "", errSenhaVazia},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := conferirSenhas(c.primeira, c.segunda)
			if !errors.Is(err, c.querErr) {
				t.Fatalf("erro = %v, queria %v", err, c.querErr)
			}
			if got != c.quer {
				t.Fatalf("senha = %q, queria %q", got, c.quer)
			}
		})
	}
}

func TestLerSenhaDeLinha(t *testing.T) {
	casos := []struct {
		nome    string
		entrada string
		quer    string
		querErr error
	}{
		{"com quebra de linha", "segredo123\n", "segredo123", nil},
		{"sem quebra de linha", "segredo123", "segredo123", nil},
		{"quebra estilo Windows", "segredo123\r\n", "segredo123", nil},
		{"preserva espacos", " com espaco \n", " com espaco ", nil},
		{"so a primeira linha", "primeira\nsegunda\n", "primeira", nil},
		{"entrada vazia", "", "", errSenhaVazia},
		{"linha em branco", "\n", "", errSenhaVazia},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := lerSenhaDeLinha(strings.NewReader(c.entrada))
			if !errors.Is(err, c.querErr) {
				t.Fatalf("erro = %v, queria %v", err, c.querErr)
			}
			if got != c.quer {
				t.Fatalf("senha = %q, queria %q", got, c.quer)
			}
		})
	}
}

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

var (
	errSenhaVazia       = errors.New("a senha não pode ser vazia")
	errSenhasDiferentes = errors.New("as senhas digitadas não conferem")
)

// lerSenhaNova pede a senha de um usuário novo.
// No terminal, pede duas vezes sem mostrar o que é digitado.
// Fora do terminal (entrada vinda de um pipe), lê uma única linha.
func lerSenhaNova() (string, error) {
	fd := int(os.Stdin.Fd())

	if !term.IsTerminal(fd) {
		return lerSenhaDeLinha(os.Stdin)
	}

	primeira, err := lerSenhaOculta(fd, "Senha: ")
	if err != nil {
		return "", err
	}

	segunda, err := lerSenhaOculta(fd, "Confirme a senha: ")
	if err != nil {
		return "", err
	}

	return conferirSenhas(primeira, segunda)
}

// lerSenhaOculta mostra a pergunta e lê a senha com o eco do terminal desligado.
func lerSenhaOculta(fd int, pergunta string) (string, error) {
	fmt.Fprint(os.Stderr, pergunta)
	senha, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("ler senha: %w", err)
	}
	return string(senha), nil
}

// lerSenhaDeLinha lê a primeira linha de r e remove só a quebra de linha do fim.
func lerSenhaDeLinha(r io.Reader) (string, error) {
	linha, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("ler senha da entrada: %w", err)
	}

	senha := strings.TrimRight(linha, "\r\n")
	if senha == "" {
		return "", errSenhaVazia
	}
	return senha, nil
}

// conferirSenhas garante que a senha não é vazia e que as duas digitações batem.
func conferirSenhas(primeira, segunda string) (string, error) {
	if primeira == "" {
		return "", errSenhaVazia
	}
	if primeira != segunda {
		return "", errSenhasDiferentes
	}
	return primeira, nil
}

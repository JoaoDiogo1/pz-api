// Package rcon conversa com o console remoto (RCON) do servidor de jogo.
package rcon

import (
	"errors"
	"fmt"
	"strings"
)

// ErrSaidaInesperada indica que a resposta do servidor não tem o formato
// esperado. É melhor falhar alto do que devolver "0 jogadores" por engano.
var ErrSaidaInesperada = errors.New("rcon: saída inesperada do comando players")

// AJUSTAR: confirme com a saída real do comando "players" quando o servidor
// ligar. Formato esperado:
//
//	Players connected (2):
//	-Diogo
//	-Amigo
const prefixoCabecalho = "Players connected"

// ParsearJogadores transforma a saída de texto do comando "players" na lista
// de nomes dos jogadores conectados. A lista nunca é nil quando não há erro.
func ParsearJogadores(saida string) ([]string, error) {
	linhas := strings.Split(strings.ReplaceAll(saida, "\r\n", "\n"), "\n")

	achouCabecalho := false
	nomes := []string{}
	for _, linha := range linhas {
		linha = strings.TrimSpace(linha)
		switch {
		case linha == "":
			continue
		case strings.HasPrefix(linha, prefixoCabecalho):
			achouCabecalho = true
		case strings.HasPrefix(linha, "-"):
			if nome := strings.TrimSpace(strings.TrimPrefix(linha, "-")); nome != "" {
				nomes = append(nomes, nome)
			}
		}
	}

	if !achouCabecalho {
		return nil, fmt.Errorf("%w: %.80q", ErrSaidaInesperada, saida)
	}
	return nomes, nil
}

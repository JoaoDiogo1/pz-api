//go:build !linux

package maquina

// espacoEmDisco só existe no Linux (a máquina do jogo); fora dele, zero.
func espacoEmDisco(string) (uint64, uint64, error) { return 0, 0, nil }

//go:build linux

package maquina

import (
	"fmt"
	"syscall"
)

// espacoEmDisco usa o statfs do sistema, o mesmo que o df consulta.
func espacoEmDisco(caminho string) (total, usado uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(caminho, &st); err != nil {
		return 0, 0, fmt.Errorf("consultar o disco %s: %w", caminho, err)
	}
	bloco := uint64(st.Bsize)
	total = st.Blocks * bloco
	usado = (st.Blocks - st.Bfree) * bloco
	return total, usado, nil
}

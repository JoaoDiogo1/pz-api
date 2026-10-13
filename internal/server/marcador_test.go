package server

import (
	"strings"
	"testing"
)

func TestMarcadorBackupOKCasaComLinhaRealDoLog(t *testing.T) {
	// Linha gravada por pz-backup.sh em /var/log/pz-backup.log.
	// Escrita à mão de propósito: se viesse da constante, um erro de
	// grafia na própria constante nunca faria o teste falhar.
	const linhaReal = "=== Backup concluido com sucesso ==="

	if !strings.Contains(linhaReal, marcadorBackupOK) {
		t.Fatalf("marcadorBackupOK = %q não aparece na linha real do log %q", marcadorBackupOK, linhaReal)
	}
}

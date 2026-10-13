package estatisticas

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A fonte de arquivo precisa servir como FonteLog; se a interface mudar,
// isto para de compilar.
var _ FonteLog = (*FonteArquivo)(nil)

func escreverLogTemporario(t *testing.T, conteudo string) string {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), "servertest_user.txt")
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("escrever log de teste: %v", err)
	}
	return caminho
}

func TestFonteArquivoLeOConteudo(t *testing.T) {
	caminho := escreverLogTemporario(t, logDeExemplo)

	antes := time.Now()
	texto, validoAte, err := NewFonteArquivo(caminho).LerLog(context.Background())
	depois := time.Now()

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if texto != logDeExemplo {
		t.Errorf("texto lido diferente do arquivo:\n%q", texto)
	}
	if validoAte.Before(antes) || validoAte.After(depois) {
		t.Errorf("validoAte = %v, queria o momento da leitura (entre %v e %v)", validoAte, antes, depois)
	}
}

func TestFonteArquivoInexistente(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "nao-existe.txt")

	_, _, err := NewFonteArquivo(caminho).LerLog(context.Background())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("erro = %v, queria arquivo inexistente", err)
	}
}

func TestFonteArquivoContextCancelado(t *testing.T) {
	caminho := escreverLogTemporario(t, logDeExemplo)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()

	_, _, err := NewFonteArquivo(caminho).LerLog(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, queria context.Canceled", err)
	}
}

func TestFonteArquivoComServico(t *testing.T) {
	caminho := escreverLogTemporario(t, logDeExemplo)
	s := NewServico(NewFonteArquivo(caminho), time.UTC)

	if err := s.Atualizar(context.Background()); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	rel, ok := s.Atual()
	if !ok || rel.EventosLidos != 3 || rel.LinhasDescartadas != 1 {
		t.Errorf("ok = %v, eventos = %d, descartadas = %d; queria true, 3, 1", ok, rel.EventosLidos, rel.LinhasDescartadas)
	}
}

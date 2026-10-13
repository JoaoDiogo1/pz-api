package estatisticas

import (
	"context"
	"fmt"
	"os"
	"time"
)

// FonteArquivo lê o log de usuários de um arquivo local.
//
// validoAte é sempre o momento da leitura. Isso está certo enquanto o servidor
// de jogo está ligado e escrevendo o arquivo. Com o servidor desligado, quem
// ficou sem saída registrada continuaria somando tempo; a fonte definitiva
// (SSM ou CloudWatch) resolve isso quando a AWS voltar.
type FonteArquivo struct {
	caminho string
}

// NewFonteArquivo cria uma fonte que lê o arquivo em caminho a cada leitura.
func NewFonteArquivo(caminho string) *FonteArquivo {
	return &FonteArquivo{caminho: caminho}
}

// LerLog devolve o conteúdo inteiro do arquivo e o momento da leitura.
func (f *FonteArquivo) LerLog(ctx context.Context) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}

	dados, err := os.ReadFile(f.caminho)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("ler %s: %w", f.caminho, err)
	}

	return string(dados), time.Now(), nil
}

package estatisticas

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// sufixoLogUsuarios é o fim do nome dos arquivos de entrada e saída de
// jogadores. O jogo cria um arquivo por execução do servidor, dentro de uma
// pasta por data: Logs/logs_2026-09-19/2026-09-19_17-19_user.txt.
const sufixoLogUsuarios = "_user.txt"

// FonteArquivo lê o log de usuários do disco local.
//
// O caminho pode ser um arquivo ou uma pasta. Com uma pasta (o caso real do
// Build 42), junta todos os *_user.txt de dentro dela e das subpastas, em
// ordem de nome. Como o nome começa com data e hora, ordem de nome é ordem
// cronológica.
//
// validoAte é sempre o momento da leitura. Isso está certo enquanto o servidor
// de jogo está ligado e escrevendo o arquivo. Com o servidor desligado, quem
// ficou sem saída registrada continuaria somando tempo.
type FonteArquivo struct {
	caminho string
}

// NewFonteArquivo cria uma fonte que lê o arquivo (ou a pasta) a cada leitura.
func NewFonteArquivo(caminho string) *FonteArquivo {
	return &FonteArquivo{caminho: caminho}
}

// LerLog devolve o conteúdo do log e o momento da leitura.
func (f *FonteArquivo) LerLog(ctx context.Context) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}

	info, err := os.Stat(f.caminho)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("ler %s: %w", f.caminho, err)
	}
	if !info.IsDir() {
		dados, err := os.ReadFile(f.caminho)
		if err != nil {
			return "", time.Time{}, fmt.Errorf("ler %s: %w", f.caminho, err)
		}
		return string(dados), time.Now(), nil
	}

	conteudo, err := lerPasta(ctx, f.caminho)
	if err != nil {
		return "", time.Time{}, err
	}
	return conteudo, time.Now(), nil
}

// lerPasta junta os *_user.txt da pasta e das subpastas, em ordem de nome.
func lerPasta(ctx context.Context, pasta string) (string, error) {
	var arquivos []string
	err := filepath.WalkDir(pasta, func(caminho string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), sufixoLogUsuarios) {
			arquivos = append(arquivos, caminho)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("procurar logs em %s: %w", pasta, err)
	}

	// Ordena pelo nome do arquivo (data e hora), não pelo caminho inteiro.
	sort.SliceStable(arquivos, func(i, j int) bool {
		return filepath.Base(arquivos[i]) < filepath.Base(arquivos[j])
	})

	var junto strings.Builder
	for _, caminho := range arquivos {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		dados, err := os.ReadFile(caminho)
		if err != nil {
			return "", fmt.Errorf("ler %s: %w", caminho, err)
		}
		junto.Write(dados)
		if len(dados) > 0 && dados[len(dados)-1] != '\n' {
			junto.WriteByte('\n') // a última linha de um arquivo não gruda na primeira do próximo
		}
	}
	return junto.String(), nil
}

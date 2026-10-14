package estatisticas

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Linhas copiadas do servidor real (Build 42), só com os SteamIDs trocados.
const (
	linhaB42ComDono = `[12-07-26 00:01:05.446] 76561190000000001(owner=76561190000000001) "joao mela cueca" fully connected (8146,11753,0).`
	linhaB42SemDono = `[12-07-26 00:55:07.335] 76561190000000002 "Apach" disconnected player (8244,11669,0).`
)

func TestParsearLinhaB42ComDono(t *testing.T) {
	evento, ok, err := ParsearLinha(linhaB42ComDono, time.UTC)
	if err != nil || !ok {
		t.Fatalf("linha real não reconhecida: ok=%v err=%v", ok, err)
	}
	quando := time.Date(2026, 7, 12, 0, 1, 5, 446_000_000, time.UTC)
	if evento.Tipo != Entrada || evento.Jogador != "joao mela cueca" || !evento.Momento.Equal(quando) {
		t.Fatalf("evento errado: %+v", evento)
	}
}

func TestParsearLinhaB42SemDono(t *testing.T) {
	evento, ok, err := ParsearLinha(linhaB42SemDono, time.UTC)
	if err != nil || !ok {
		t.Fatalf("linha real não reconhecida: ok=%v err=%v", ok, err)
	}
	if evento.Tipo != Saida || evento.Jogador != "Apach" {
		t.Fatalf("evento errado: %+v", evento)
	}
}

func TestParsearLinhaDonoMalformadoIgnora(t *testing.T) {
	linha := `[12-07-26 00:01:05.446] 76561190000000001(owner=abc) "x" fully connected (1,1,0).`
	if _, ok, err := ParsearLinha(linha, time.UTC); ok || err != nil {
		t.Fatalf("linha malformada deveria ser ignorada: ok=%v err=%v", ok, err)
	}
}

// gravar cria o arquivo (e as pastas) com o conteúdo.
func gravar(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFonteArquivoPastaJuntaEmOrdem(t *testing.T) {
	pasta := t.TempDir()
	// Criados fora de ordem e em pastas diferentes, como no servidor.
	gravar(t, filepath.Join(pasta, "logs_2026-09-20", "2026-09-19_22-21_user.txt"), "C\n")
	gravar(t, filepath.Join(pasta, "logs_2026-09-14", "2026-09-14_00-30_user.txt"), "A") // sem \n no fim
	gravar(t, filepath.Join(pasta, "logs_2026-09-19", "2026-09-19_17-19_user.txt"), "B\n")
	gravar(t, filepath.Join(pasta, "logs_2026-09-19", "2026-09-19_17-19_chat.txt"), "NAO\n")
	gravar(t, filepath.Join(pasta, "2026-10-14_18-17_user.txt"), "D\n") // sessão atual, na raiz

	conteudo, _, err := NewFonteArquivo(pasta).LerLog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if conteudo != "A\nB\nC\nD\n" {
		t.Fatalf("conteúdo = %q, quero %q", conteudo, "A\nB\nC\nD\n")
	}
}

func TestFonteArquivoPastaVazia(t *testing.T) {
	conteudo, _, err := NewFonteArquivo(t.TempDir()).LerLog(context.Background())
	if err != nil || conteudo != "" {
		t.Fatalf("pasta vazia: conteúdo=%q err=%v", conteudo, err)
	}
}

func TestFonteArquivoCaminhoInexistente(t *testing.T) {
	_, _, err := NewFonteArquivo(filepath.Join(t.TempDir(), "nao-existe")).LerLog(context.Background())
	if err == nil || !strings.Contains(err.Error(), "nao-existe") {
		t.Fatalf("esperava erro citando o caminho, veio %v", err)
	}
}

func TestFonteArquivoPastaPassaPeloParser(t *testing.T) {
	pasta := t.TempDir()
	gravar(t, filepath.Join(pasta, "logs_2026-07-12", "2026-07-12_00-00_user.txt"), linhaB42ComDono+"\n"+linhaB42SemDono+"\n")

	conteudo, _, err := NewFonteArquivo(pasta).LerLog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	eventos, descartadas, err := ParsearLog(strings.NewReader(conteudo), time.UTC)
	if err != nil || descartadas != 0 || len(eventos) != 2 {
		t.Fatalf("eventos=%d descartadas=%d err=%v", len(eventos), descartadas, err)
	}
}

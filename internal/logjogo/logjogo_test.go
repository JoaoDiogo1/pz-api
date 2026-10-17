package logjogo

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func arquivo(t *testing.T, conteudo string) string {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), "server-console.txt")
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return caminho
}

func acrescentar(t *testing.T, caminho, texto string) {
	t.Helper()
	f, err := os.OpenFile(caminho, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(texto); err != nil {
		t.Fatal(err)
	}
}

func TestLerDoComecoEAcompanhar(t *testing.T) {
	caminho := arquivo(t, "linha 1\nlinha 2\nmeia")
	l := New(caminho)

	tr, err := l.Ler(0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tr.Linhas, []string{"linha 1", "linha 2"}) {
		t.Fatalf("linhas = %q (a linha sem \\n deveria esperar)", tr.Linhas)
	}

	acrescentar(t, caminho, " linha\nlinha 4\n")
	tr, err = l.Ler(tr.Proximo)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tr.Linhas, []string{"meia linha", "linha 4"}) {
		t.Fatalf("linhas novas = %q", tr.Linhas)
	}

	tr2, _ := l.Ler(tr.Proximo)
	if len(tr2.Linhas) != 0 || tr2.Proximo != tr.Proximo {
		t.Errorf("sem novidade deveria vir vazio e na mesma posição: %+v", tr2)
	}
}

func TestPrimeiraLeituraMostraSoOFinal(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 5000; i++ {
		b.WriteString("linha antiga bem comprida para encher o arquivo\n")
	}
	b.WriteString("ULTIMA\n")
	tr, err := New(arquivo(t, b.String())).Ler(-1)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Linhas[len(tr.Linhas)-1] != "ULTIMA" {
		t.Errorf("última linha = %q", tr.Linhas[len(tr.Linhas)-1])
	}
	if tr.Linhas[0] != "linha antiga bem comprida para encher o arquivo" {
		t.Errorf("a primeira linha veio cortada: %q", tr.Linhas[0])
	}
	if len(tr.Linhas) > 400 {
		t.Errorf("veio coisa demais na primeira leitura: %d linhas", len(tr.Linhas))
	}
}

func TestArquivoQueEncolheuRecomeca(t *testing.T) {
	caminho := arquivo(t, "novo log\n")
	tr, err := New(caminho).Ler(99999)
	if err != nil {
		t.Fatal(err)
	}
	if !tr.Reiniciado || !reflect.DeepEqual(tr.Linhas, []string{"novo log"}) {
		t.Errorf("trecho = %+v", tr)
	}
}

func TestLinhasSaemMascaradas(t *testing.T) {
	tr, _ := New(arquivo(t, "LOG : jogador conectou de 177.45.10.2\r\n")).Ler(0)
	if !reflect.DeepEqual(tr.Linhas, []string{"LOG : jogador conectou de IP-OCULTO"}) {
		t.Errorf("linhas = %q", tr.Linhas)
	}
}

func TestArquivoInexistente(t *testing.T) {
	if _, err := New(filepath.Join(t.TempDir(), "nao-existe.txt")).Ler(0); err == nil {
		t.Error("esperava erro")
	}
}

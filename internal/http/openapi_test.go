package http

import (
	"bufio"
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/JoaoDiogo1/pz-api/api"
)

// rotaDoMux casa as linhas de rotas.go como
// mux.HandleFunc("GET /jobs/{id}", ...) e captura "GET /jobs/{id}".
var rotaDoMux = regexp.MustCompile(`mux\.HandleFunc\("([A-Z]+ /[^"]*)"`)

// rotasRegistradas lê o próprio rotas.go e devolve "MÉTODO /caminho" de cada rota.
func rotasRegistradas(t *testing.T) []string {
	t.Helper()
	fonte, err := os.ReadFile("rotas.go")
	if err != nil {
		t.Fatalf("ler rotas.go: %v", err)
	}
	var rotas []string
	for _, m := range rotaDoMux.FindAllStringSubmatch(string(fonte), -1) {
		rotas = append(rotas, m[1])
	}
	slices.Sort(rotas)
	return rotas
}

// rotasDocumentadas lê a seção paths do openapi.yaml. O arquivo segue um
// formato fixo: caminho com 2 espaços ("  /status:") e método com 4 ("    get:").
// Não é um leitor de YAML completo, e não precisa ser: o arquivo é nosso.
func rotasDocumentadas(t *testing.T, yaml []byte) []string {
	t.Helper()
	var rotas []string
	var caminho string
	dentroDePaths := false

	linhas := bufio.NewScanner(bytes.NewReader(yaml))
	for linhas.Scan() {
		linha := linhas.Text()
		chaveDoTopo := linha != "" && linha[0] != ' ' && linha[0] != '#'

		switch {
		case chaveDoTopo:
			dentroDePaths = linha == "paths:"
		case !dentroDePaths:
		case strings.HasPrefix(linha, "  /") && strings.HasSuffix(linha, ":"):
			caminho = strings.TrimSuffix(strings.TrimSpace(linha), ":")
		case len(linha) > 4 && linha[:4] == "    " && linha[4] != ' ' && strings.HasSuffix(linha, ":"):
			metodo := strings.TrimSuffix(strings.TrimSpace(linha), ":")
			rotas = append(rotas, strings.ToUpper(metodo)+" "+caminho)
		}
	}
	if err := linhas.Err(); err != nil {
		t.Fatalf("ler openapi.yaml: %v", err)
	}
	slices.Sort(rotas)
	return rotas
}

// A documentação nunca pode ficar para trás: toda rota do mux precisa estar no
// openapi.yaml, e o openapi.yaml não pode documentar rota que não existe.
func TestOpenAPIDocumentaTodasAsRotas(t *testing.T) {
	registradas := rotasRegistradas(t)
	documentadas := rotasDocumentadas(t, api.Especificacao)

	if len(registradas) == 0 {
		t.Fatal("nenhuma rota encontrada em rotas.go: a expressão regular deixou de casar")
	}
	for _, r := range registradas {
		if !slices.Contains(documentadas, r) {
			t.Errorf("rota %q existe em rotas.go mas falta no api/openapi.yaml", r)
		}
	}
	for _, d := range documentadas {
		if !slices.Contains(registradas, d) {
			t.Errorf("rota %q está no api/openapi.yaml mas não existe em rotas.go", d)
		}
	}
}

// Linhas literais no formato do arquivo, para o leitor não aprovar qualquer coisa.
func TestRotasDocumentadasLeSoAPaths(t *testing.T) {
	yaml := []byte(strings.Join([]string{
		"openapi: 3.0.3",
		"info:",
		"  title: teste",
		"paths:",
		"  /status:",
		"    get:",
		"      summary: estado",
		"      responses:",
		"        '200':",
		"  /jobs/{id}:",
		"    get:",
		"      parameters:",
		"  /login:",
		"    post:",
		"components:",
		"  responses:",
		"    get:",
	}, "\n"))

	got := rotasDocumentadas(t, yaml)
	want := []string{"GET /jobs/{id}", "GET /status", "POST /login"}
	if !slices.Equal(got, want) {
		t.Errorf("rotas = %v, queria %v", got, want)
	}
}

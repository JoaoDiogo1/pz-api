package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// distFalso imita a saída do npm run build: index.html, assets e ícone.
var distFalso = fstest.MapFS{
	"index.html":           {Data: []byte(`<!doctype html><html><head><title>Painel pz-api</title></head><body><div id="root"></div></body></html>`)},
	"assets/index-abc.css": {Data: []byte(`body{margin:0}`)},
	"assets/index-abc.js":  {Data: []byte(`console.log("painel")`)},
	"favicon.svg":          {Data: []byte(`<svg></svg>`)},
}

// pedir registra o painel num mux novo (com uma rota só-POST de exemplo,
// como a /login da API) e faz uma requisição.
func pedir(t *testing.T, dist fs.FS, metodo, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {})
	registrar(mux, dist)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(metodo, caminho, nil))
	return rec
}

func TestPaginaInicial(t *testing.T) {
	rec := pedir(t, distFalso, http.MethodGet, "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
	}
	if tipo := rec.Header().Get("Content-Type"); !strings.HasPrefix(tipo, "text/html") {
		t.Errorf("Content-Type = %q, queria text/html", tipo)
	}
	if !strings.Contains(rec.Body.String(), `<div id="root">`) {
		t.Errorf("a página não parece ser o painel:\n%s", rec.Body.String())
	}
}

func TestArquivosDoVite(t *testing.T) {
	casos := []struct {
		caminho  string
		querTipo string
	}{
		{"/assets/index-abc.css", "text/css"},
		{"/assets/index-abc.js", "text/javascript"},
		{"/favicon.svg", "image/svg+xml"},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			rec := pedir(t, distFalso, http.MethodGet, c.caminho)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
			}
			if tipo := rec.Header().Get("Content-Type"); !strings.HasPrefix(tipo, c.querTipo) {
				t.Errorf("Content-Type = %q, queria %s", tipo, c.querTipo)
			}
		})
	}
}

func TestArquivoInexistente(t *testing.T) {
	if rec := pedir(t, distFalso, http.MethodGet, "/assets/nao-existe.js"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, queria %d", rec.Code, http.StatusNotFound)
	}
}

func TestCaminhoDesconhecido(t *testing.T) {
	if rec := pedir(t, distFalso, http.MethodGet, "/qualquer-coisa"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, queria %d", rec.Code, http.StatusNotFound)
	}
}

func TestRotaSoPostContinuaRespondendo405(t *testing.T) {
	// Se o painel fosse registrado como "GET /", este GET cairia no painel.
	if rec := pedir(t, distFalso, http.MethodGet, "/login"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /login: status = %d, queria %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestDocsMostraOPainel(t *testing.T) {
	rec := pedir(t, distFalso, http.MethodGet, "/docs")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `<div id="root">`) {
		t.Errorf("/docs deveria devolver a página do painel:\n%s", rec.Body.String())
	}
}

func TestEspecificacaoOpenAPI(t *testing.T) {
	// Responde mesmo sem build: a especificação vem do pacote api, não do Vite.
	semBuild := fstest.MapFS{".gitkeep": {Data: nil}}

	rec := pedir(t, semBuild, http.MethodGet, "/openapi.yaml")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusOK)
	}
	if tipo := rec.Header().Get("Content-Type"); !strings.HasPrefix(tipo, "application/yaml") {
		t.Errorf("Content-Type = %q, queria application/yaml", tipo)
	}
	if !strings.HasPrefix(rec.Body.String(), "openapi: 3.0.3\n") {
		t.Errorf("o corpo não começa com a versão do OpenAPI:\n%.80s", rec.Body.String())
	}
}

func TestSemBuildAvisa(t *testing.T) {
	semBuild := fstest.MapFS{".gitkeep": {Data: nil}}

	for _, caminho := range []string{"/", "/docs"} {
		rec := pedir(t, semBuild, http.MethodGet, caminho)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s: status = %d, queria %d", caminho, rec.Code, http.StatusServiceUnavailable)
		}
		if !strings.Contains(rec.Body.String(), "npm run build") {
			t.Errorf("%s: corpo = %q, queria a dica do npm run build", caminho, rec.Body.String())
		}
	}
}

// O embed precisa compilar e registrar sem pânico, com ou sem build.
func TestRegistrarComArquivosEmbutidos(t *testing.T) {
	Registrar(http.NewServeMux())
}

func TestCacheDaPaginaEDosArquivos(t *testing.T) {
	for _, caminho := range []string{"/", "/docs"} {
		if c := pedir(t, distFalso, http.MethodGet, caminho).Header().Get("Cache-Control"); c != "no-cache" {
			t.Errorf("%s: Cache-Control = %q, queria no-cache (senão o navegador mostra o painel antigo)", caminho, c)
		}
	}
	if c := pedir(t, distFalso, http.MethodGet, "/assets/index-abc.js").Header().Get("Cache-Control"); !strings.Contains(c, "immutable") {
		t.Errorf("/assets: Cache-Control = %q, queria immutable (o nome muda a cada versão)", c)
	}
}

// Package web embute no binário o painel compilado pelo Vite (pasta dist) e o
// registra nas rotas HTTP.
package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/JoaoDiogo1/pz-api/api"
)

// all: inclui também o .gitkeep, para a pasta existir (e compilar) mesmo antes
// do primeiro npm run build.
//
//go:embed all:dist
var arquivos embed.FS

const avisoSemBuild = "painel não compilado: rode npm run build na pasta frontend"

// Registrar coloca no mux o painel embutido no binário.
func Registrar(mux *http.ServeMux) {
	dist, err := fs.Sub(arquivos, "dist")
	if err != nil {
		panic(err) // só acontece se o embed mudar de pasta: erro de programação
	}
	registrar(mux, dist)
}

// registrar recebe os arquivos como parâmetro para o teste usar um fs falso,
// sem depender de o npm run build ter sido feito.
//
// Rotas: a página em "/" (só a raiz exata) e em "/docs" (o painel decide
// mostrar a documentação), os arquivos gerados pelo Vite em "/assets/", o
// ícone em "/favicon.svg" e a especificação em "/openapi.yaml". O "{$}" é
// importante: um padrão "GET /" sozinho casaria com qualquer GET (inclusive
// GET /login), e as rotas só-POST deixariam de responder 405.
func registrar(mux *http.ServeMux, dist fs.FS) {
	// A especificação não depende do npm run build: responde sempre.
	mux.HandleFunc("GET /openapi.yaml", servirEspecificacao)

	paginas := []string{"GET /{$}", "GET /docs"}

	if _, err := fs.Stat(dist, "index.html"); err != nil {
		for _, pagina := range paginas {
			mux.HandleFunc(pagina, func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, avisoSemBuild, http.StatusServiceUnavailable)
			})
		}
		return
	}

	for _, pagina := range paginas {
		mux.HandleFunc(pagina, func(w http.ResponseWriter, r *http.Request) {
			// A página aponta para os arquivos da versão atual; se o navegador
			// guardasse uma cópia, continuaria mostrando o painel antigo depois
			// de cada atualização. no-cache = sempre confere antes de usar.
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, dist, "index.html")
		})
	}
	// Os arquivos de /assets/ têm o hash do conteúdo no nome: mudou o
	// conteúdo, muda o nome. Por isso podem ficar guardados por um ano.
	arquivosVite := http.FileServerFS(dist)
	mux.HandleFunc("GET /assets/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		arquivosVite.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "favicon.svg")
	})
}

// servirEspecificacao devolve o openapi.yaml embutido no pacote api.
func servirEspecificacao(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Write(api.Especificacao)
}

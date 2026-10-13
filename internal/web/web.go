// Package web embute no binário o painel compilado pelo Vite (pasta dist) e o
// registra nas rotas HTTP.
package web

import (
	"embed"
	"io/fs"
	"net/http"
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
// Rotas: a página em "/" (só a raiz exata), os arquivos gerados pelo Vite em
// "/assets/" e o ícone em "/favicon.svg". O "{$}" é importante: um padrão
// "GET /" sozinho casaria com qualquer GET (inclusive GET /login), e as rotas
// só-POST deixariam de responder 405.
func registrar(mux *http.ServeMux, dist fs.FS) {
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, avisoSemBuild, http.StatusServiceUnavailable)
		})
		return
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "index.html")
	})
	mux.Handle("GET /assets/", http.FileServerFS(dist))
	mux.HandleFunc("GET /favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "favicon.svg")
	})
}

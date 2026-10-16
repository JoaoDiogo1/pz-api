package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/limite"
	"github.com/JoaoDiogo1/pz-api/internal/origem"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

const segredoDeTeste = "segredo-de-teste-com-mais-de-32-caracteres"

func rotasComSegredo(t *testing.T, opcoes ...Opcao) http.Handler {
	t.Helper()
	s, err := store.Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}
	usuarios := auth.NewGerenciadorUsuarios(s)
	if err := usuarios.CriarUsuario(context.Background(), "diogo", "senha-certa", false); err != nil {
		t.Fatalf("criar usuario: %v", err)
	}
	servidor := server.NewServidor(&clienteFalso{}, &remotoFalso{}, jobs.NewRegistro())
	opcoes = append(opcoes, ComSegredoOrigem(segredoDeTeste))
	return NewHandlers(servidor, usuarios, opcoes...).Rotas()
}

func TestRotasExigemOCabecalhoSecreto(t *testing.T) {
	rotas := rotasComSegredo(t)

	semCabecalho := httptest.NewRequest(http.MethodGet, "/saude", nil)
	semCabecalho.RemoteAddr = "203.0.113.7:1234"
	rec := httptest.NewRecorder()
	rotas.ServeHTTP(rec, semCabecalho)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sem o cabeçalho: status %d, esperava 403", rec.Code)
	}

	comCabecalho := httptest.NewRequest(http.MethodGet, "/saude", nil)
	comCabecalho.RemoteAddr = "203.0.113.7:1234"
	comCabecalho.Header.Set(origem.Cabecalho, segredoDeTeste)
	rec = httptest.NewRecorder()
	rotas.ServeHTTP(rec, comCabecalho)
	if rec.Code != http.StatusOK {
		t.Fatalf("com o cabeçalho: status %d, esperava 200", rec.Code)
	}
}

// Com o segredo ligado, o limite conta pelo IP do visitante (que o CloudFront
// informa), e não pelo IP do CloudFront, que é o mesmo para muita gente.
func TestLimiteDeLoginUsaOIPDoVisitante(t *testing.T) {
	rotas := rotasComSegredo(t, ComLimiteLogin(limite.New(1, 15*time.Minute)))

	tentar := func(visitante, senha string) int {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"diogo","senha":"`+senha+`"}`))
		req.RemoteAddr = "130.176.0.10:443" // um IP do CloudFront, igual para os dois
		req.Header.Set(origem.Cabecalho, segredoDeTeste)
		req.Header.Set("CloudFront-Viewer-Address", visitante+":50000")
		rec := httptest.NewRecorder()
		rotas.ServeHTTP(rec, req)
		return rec.Code
	}

	tentar("203.0.113.7", "errada")
	if code := tentar("203.0.113.7", "senha-certa"); code != http.StatusTooManyRequests {
		t.Fatalf("o visitante que errou: status %d, esperava 429", code)
	}
	if code := tentar("198.51.100.4", "senha-certa"); code != http.StatusOK {
		t.Fatalf("outro visitante pelo mesmo CloudFront: status %d, esperava 200", code)
	}
}

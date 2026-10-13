package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/presenca"
)

// leitorPresencaFalso devolve sempre a foto que o teste escolheu.
type leitorPresencaFalso struct{ foto presenca.Foto }

func (f leitorPresencaFalso) Atual() presenca.Foto { return f.foto }

// pedirJogadores faz GET /jogadores passando pelas rotas reais (mux + middleware).
func pedirJogadores(t *testing.T, h *Handlers, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/jogadores", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.Rotas().ServeHTTP(rec, req)
	return rec
}

func TestJogadoresSemLoginDevolve401(t *testing.T) {
	h, _ := montarHandlersDeTeste(t)
	h.presenca = leitorPresencaFalso{}

	rec := pedirJogadores(t, h, nil)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestJogadoresUsuarioComumVeAFoto(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	quando := time.Date(2026, 10, 13, 13, 0, 0, 0, time.UTC)
	h.presenca = leitorPresencaFalso{foto: presenca.Foto{
		Jogadores:    []string{"Diogo", "Amigo"},
		AtualizadoEm: quando,
		Disponivel:   true,
	}}
	cookie := criarSessao(t, usuarios, "amigo", false) // usuário comum, não admin

	rec := pedirJogadores(t, h, cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got presenca.Foto
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("corpo não é JSON válido: %v", err)
	}
	if !got.Disponivel || !slices.Equal(got.Jogadores, []string{"Diogo", "Amigo"}) || !got.AtualizadoEm.Equal(quando) {
		t.Errorf("foto = %+v, não bate com a esperada", got)
	}
}

func TestJogadoresIndisponivelDevolveListaVaziaENaoNull(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	h.presenca = leitorPresencaFalso{foto: presenca.Foto{Jogadores: []string{}}}
	cookie := criarSessao(t, usuarios, "amigo", false)

	rec := pedirJogadores(t, h, cookie)

	corpo := rec.Body.String()
	if !strings.Contains(corpo, `"jogadores":[]`) {
		t.Errorf("corpo = %s, want jogadores como lista vazia []", corpo)
	}
	if !strings.Contains(corpo, `"disponivel":false`) {
		t.Errorf("corpo = %s, want disponivel false", corpo)
	}
}

func TestJogadoresSemPresencaConfiguradaDevolve503(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t) // sem ComPresenca: h.presenca é nil
	cookie := criarSessao(t, usuarios, "amigo", false)

	rec := pedirJogadores(t, h, cookie)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestJogadoresRejeitaMetodoPost(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	h.presenca = leitorPresencaFalso{}
	cookie := criarSessao(t, usuarios, "amigo", false)

	req := httptest.NewRequest(http.MethodPost, "/jogadores", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.Rotas().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestComPresencaLigaOLeitor(t *testing.T) {
	if h := NewHandlers(nil, nil); h.presenca != nil {
		t.Error("sem opção, presenca deveria ser nil")
	}
	if h := NewHandlers(nil, nil, ComPresenca(leitorPresencaFalso{})); h.presenca == nil {
		t.Error("com ComPresenca, presenca deveria estar preenchida")
	}
}

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// rankingFalso devolve um jogador por chamada e anota o "desde" pedido.
type rankingFalso struct{ pedidos []time.Time }

func (f *rankingFalso) Ler(desde time.Time) (ranking.Ranking, error) {
	f.pedidos = append(f.pedidos, desde)
	return ranking.Ranking{Jogadores: []ranking.Jogador{{Nome: "Corvo", HorasVivo: 12, Vivo: true}, {Nome: "jogador", Vivo: true}}, Especialistas: []ranking.Especialista{}, Mortes: []ranking.Morte{}}, nil
}

func abrirStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.TempDir() + "/temporadas.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s
}

func postar(t *testing.T, rotas http.Handler, caminho, corpo string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, caminho, strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	rotas.ServeHTTP(rec, req)
	return rec
}

func TestRankingSemConfiguracao(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)
	rotas := h.Rotas()
	if rec := pedirAdmin(t, rotas, "/ranking", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d", rec.Code)
	}
	for _, c := range []string{"/ranking", "/temporadas"} {
		if rec := pedirAdmin(t, rotas, c, jogador); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s sem configuração: %d, esperava 503", c, rec.Code)
		}
	}
	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"T1"}`, admin); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("nova temporada sem configuração: %d", rec.Code)
	}
}

func TestRankingETemporadas(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rk := &rankingFalso{}
	s := abrirStore(t)
	evs := &eventosFalsos{}
	ComRanking(rk, s)(h)
	ComEventos(evs)(h)
	rotas := h.Rotas()
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)

	// Sem temporada: ranking de todo o log.
	rec := pedirAdmin(t, rotas, "/ranking", jogador)
	var resp struct {
		Eu        string                 `json:"eu"`
		Temporada *struct{ Nome string } `json:"temporada"`
		Jogadores []ranking.Jogador      `json:"jogadores"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Temporada != nil || len(resp.Jogadores) != 2 {
		t.Fatalf("ranking sem temporada: %d %s", rec.Code, rec.Body)
	}
	if resp.Eu != "jogador" {
		t.Errorf("eu = %q, queria o jogador com o nome do usuário logado", resp.Eu)
	}
	if !rk.pedidos[0].IsZero() {
		t.Errorf("sem temporada devia pedir desde zero, pediu %v", rk.pedidos[0])
	}

	// Só admin abre temporada.
	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"T1"}`, jogador); rec.Code != http.StatusForbidden {
		t.Errorf("jogador abrindo temporada: %d, esperava 403", rec.Code)
	}
	for _, corpo := range []string{`{"nome":""}`, `{"nome":"` + strings.Repeat("x", 61) + `"}`, `{"nome":"T1","inicio":"16/10/2026"}`, `{"nome":"T1","inicio":"2999-01-01"}`, `nada`} {
		if rec := postar(t, rotas, "/servidor/temporada", corpo, admin); rec.Code != http.StatusBadRequest {
			t.Errorf("corpo %s: %d, esperava 400", corpo, rec.Code)
		}
	}

	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"Temporada 1 - mundo do Draxter","inicio":"2026-10-16"}`, admin); rec.Code != http.StatusCreated {
		t.Fatalf("abrir T1: %d %s", rec.Code, rec.Body)
	}
	rec = pedirAdmin(t, rotas, "/ranking", jogador)
	if json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Temporada == nil || resp.Temporada.Nome != "Temporada 1 - mundo do Draxter" {
		t.Fatalf("ranking com temporada: %s", rec.Body)
	}
	if ultimo := rk.pedidos[len(rk.pedidos)-1]; !ultimo.Equal(time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("devia pedir desde o início da temporada, pediu %v", ultimo)
	}

	// Abrir a segunda encerra a primeira com a foto do ranking.
	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"Temporada 2"}`, admin); rec.Code != http.StatusCreated {
		t.Fatalf("abrir T2: %d %s", rec.Code, rec.Body)
	}
	rec = pedirAdmin(t, rotas, "/temporadas", jogador)
	var lista []struct {
		Nome string
		Fim  *time.Time
		Foto *ranking.Ranking
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &lista) != nil || len(lista) != 2 {
		t.Fatalf("temporadas: %d %s", rec.Code, rec.Body)
	}
	if lista[0].Nome != "Temporada 2" || lista[0].Fim != nil || lista[0].Foto != nil {
		t.Errorf("atual = %+v", lista[0])
	}
	if lista[1].Fim == nil || lista[1].Foto == nil || len(lista[1].Foto.Jogadores) != 2 || lista[1].Foto.Jogadores[0].Nome != "Corvo" {
		t.Errorf("encerrada sem foto: %+v", lista[1])
	}
	if len(evs.linhas) != 2 || evs.linhas[1] != "admin|temporada" {
		t.Errorf("eventos = %+v", evs.linhas)
	}
}

package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// rankingFalso devolve dois jogadores e anota o "desde" e os extras pedidos.
type rankingFalso struct {
	pedidos []time.Time
	extras  []ranking.Extras
}

func (f *rankingFalso) Ler(desde time.Time, extras ranking.Extras) (ranking.Ranking, error) {
	f.pedidos = append(f.pedidos, desde)
	f.extras = append(f.extras, extras)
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

func TestCondecorarEPodios(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rk := &rankingFalso{}
	s := abrirStore(t)
	evs := &eventosFalsos{}
	ComRanking(rk, s)(h)
	ComEventos(evs)(h)
	rotas := h.Rotas()
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)

	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"T1","inicio":"2026-01-01"}`, admin); rec.Code != http.StatusCreated {
		t.Fatalf("abrir T1: %d", rec.Code)
	}
	evs.linhas = nil
	if rec := postar(t, rotas, "/servidor/condecorar", `{"jogador":"Corvo","medalha":"heroico:heroi"}`, jogador); rec.Code != http.StatusForbidden {
		t.Errorf("jogador condecorando: %d, esperava 403", rec.Code)
	}
	for _, corpo := range []string{
		`{"jogador":"","medalha":"heroico:heroi"}`,
		`{"jogador":"` + strings.Repeat("x", 41) + `","medalha":"heroico:heroi"}`,
		`{"jogador":"Corvo","medalha":"heroico:nao-existe"}`,
		`{"jogador":"Corvo","medalha":"heroico:honra","motivo":"  "}`, // lendária sem motivo
		`{"jogador":"Corvo","medalha":"trilha:atirador"}`,             // trilha sem nível
		`{"jogador":"Corvo","medalha":"trilha:atirador","nivel":5}`,   // nível fora
		`{"jogador":"Corvo","medalha":"heroico:heroi","motivo":"` + strings.Repeat("x", 121) + `"}`,
		`nada`,
	} {
		if rec := postar(t, rotas, "/servidor/condecorar", corpo, admin); rec.Code != http.StatusBadRequest {
			t.Errorf("corpo %s: %d, esperava 400", corpo, rec.Code)
		}
	}
	rec := postar(t, rotas, "/servidor/condecorar", `{"jogador":" Corvo ","medalha":"heroico:honra","motivo":" Defendeu a base contra 40 NPCs "}`, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("condecorar: %d %s", rec.Code, rec.Body)
	}
	var criada struct{ ID int64 }
	if err := json.Unmarshal(rec.Body.Bytes(), &criada); err != nil || criada.ID == 0 {
		t.Fatalf("resposta = %s", rec.Body)
	}
	if rec := postar(t, rotas, "/servidor/condecorar", `{"jogador":"jogador","medalha":"trilha:atirador","nivel":2,"motivo":""}`, admin); rec.Code != http.StatusCreated {
		t.Fatalf("condecorar trilha: %d %s", rec.Code, rec.Body)
	}
	if len(evs.linhas) != 2 || evs.linhas[0] != "admin|condecoracao" {
		t.Errorf("eventos = %+v", evs.linhas)
	}

	// A medalha chega ao ranking, e a temporada encerrada vira pódio com a
	// lendária no Hall da fama.
	time.Sleep(2 * time.Millisecond) // o fim da T1 fica depois das medalhas
	if rec := postar(t, rotas, "/servidor/temporada", `{"nome":"T2"}`, admin); rec.Code != http.StatusCreated {
		t.Fatalf("abrir T2: %d", rec.Code)
	}
	foto := rk.extras[len(rk.extras)-1]
	if len(foto.Concedidas) != 2 || foto.Concedidas[0].Jogador != "Corvo" || foto.Concedidas[0].Medalha != "heroico:honra" ||
		foto.Concedidas[0].Motivo != "Defendeu a base contra 40 NPCs" || foto.Concedidas[0].Por != "admin" || foto.Concedidas[1].Nivel != 2 {
		t.Errorf("concedidas na foto da T1 = %+v", foto.Concedidas)
	}
	if rec := pedirAdmin(t, rotas, "/ranking", jogador); rec.Code != http.StatusOK {
		t.Fatalf("ranking: %d", rec.Code)
	}
	e := rk.extras[len(rk.extras)-1]
	if len(e.Podios) != 1 || e.Podios[0].Temporada != "T1" || strings.Join(e.Podios[0].Jogadores, ",") != "Corvo,jogador" {
		t.Fatalf("pódios = %+v", e.Podios)
	}
	if l := e.Podios[0].Lendarios; len(l) != 1 || l[0].Jogador != "Corvo" || l[0].Nome != "Medalha de Honra" {
		t.Errorf("lendários da T1 = %+v", l)
	}

	// Lista do admin e retirar.
	if rec := pedirAdmin(t, rotas, "/admin/condecoracoes", jogador); rec.Code != http.StatusForbidden {
		t.Errorf("jogador listando: %d", rec.Code)
	}
	// Na T2 (começou agora) a lista da temporada está vazia; as da T1 continuam no banco.
	rec = pedirAdmin(t, rotas, "/admin/condecoracoes", admin)
	var lista struct {
		Concedidas []struct{ ID int64 }
		Emojis     []string
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &lista) != nil || len(lista.Concedidas) != 0 || len(lista.Emojis) == 0 {
		t.Errorf("lista = %d %s", rec.Code, rec.Body)
	}
	if rec := postar(t, rotas, "/servidor/condecorar/retirar", fmt.Sprintf(`{"id":%d}`, criada.ID), admin); rec.Code != http.StatusOK {
		t.Fatalf("retirar: %d %s", rec.Code, rec.Body)
	}
	if rec := postar(t, rotas, "/servidor/condecorar/retirar", fmt.Sprintf(`{"id":%d}`, criada.ID), admin); rec.Code != http.StatusNotFound {
		t.Errorf("retirar de novo: %d", rec.Code)
	}
	if rec := postar(t, rotas, "/servidor/condecorar/retirar", `{"id":0}`, admin); rec.Code != http.StatusBadRequest {
		t.Errorf("retirar sem id: %d", rec.Code)
	}
}

func TestVisualDoNome(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rk := &rankingFalso{}
	s := abrirStore(t)
	evs := &eventosFalsos{}
	ComRanking(rk, s)(h)
	ComEventos(evs)(h)
	rotas := h.Rotas()
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)

	if rec := postar(t, rotas, "/servidor/visual", `{"jogador":"Sly","cor":"vermelho"}`, jogador); rec.Code != http.StatusForbidden {
		t.Errorf("jogador personalizando: %d", rec.Code)
	}
	for _, corpo := range []string{
		`{"jogador":"Sly","cor":"dourado"}`,
		`{"jogador":"Sly","efeito":"explodindo"}`,
		`{"jogador":"Sly","emojis":["💀","🩸","🕷️","☠️"]}`,
		`{"jogador":"Sly","emojis":["🍕"]}`,
		`{"jogador":"Sly","titulo":"` + strings.Repeat("x", 31) + `"}`,
		`{"jogador":"","cor":"vermelho"}`,
	} {
		if rec := postar(t, rotas, "/servidor/visual", corpo, admin); rec.Code != http.StatusBadRequest {
			t.Errorf("corpo %s: %d, esperava 400", corpo, rec.Code)
		}
	}
	if rec := postar(t, rotas, "/servidor/visual", `{"jogador":"Sly","cor":"vermelho","efeito":"sangue","emojis":["💀","🩸","💀"],"titulo":"  O   Açougueiro "}`, admin); rec.Code != http.StatusOK {
		t.Fatalf("salvar: %d %s", rec.Code, rec.Body)
	}
	pedirAdmin(t, rotas, "/ranking", jogador)
	v := rk.extras[len(rk.extras)-1].Visuais["sly"]
	if v.Cor != "vermelho" || v.Efeito != "sangue" || strings.Join(v.Emojis, "") != "💀🩸" || v.Titulo != "O Açougueiro" {
		t.Errorf("visual = %+v", v)
	}
	if rec := postar(t, rotas, "/servidor/visual/limpar", `{"jogador":"SLY"}`, admin); rec.Code != http.StatusOK {
		t.Fatalf("limpar: %d", rec.Code)
	}
	pedirAdmin(t, rotas, "/ranking", jogador)
	if _, ok := rk.extras[len(rk.extras)-1].Visuais["sly"]; ok {
		t.Error("visual continuou depois de limpar")
	}
	if len(evs.linhas) != 2 || evs.linhas[0] != "admin|visual" {
		t.Errorf("eventos = %+v", evs.linhas)
	}
}

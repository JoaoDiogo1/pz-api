package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ponte"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
)

type ponteFalsa struct {
	dados ponte.Dados
	err   error
}

func (p ponteFalsa) Ler() (ponte.Dados, error) { return p.dados, p.err }

func TestPersonagemSoDoProprioJogador(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)
	rotas := h.Rotas()
	if rec := pedirAdmin(t, rotas, "/personagem", jogador); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sem o mod: %d", rec.Code)
	}

	quando := time.Date(2026, 11, 3, 18, 0, 0, 0, time.UTC)
	ComPonte(ponteFalsa{dados: ponte.Dados{
		Fichas:  map[string]json.RawMessage{"Jogador": json.RawMessage(`{"nome":"Beau Ferry","saude":77}`)},
		Resumos: map[string]ranking.FotoResumo{"Jogador": {RecebidaEm: quando.UnixMilli()}},
	}})(h)
	rotas = h.Rotas()
	if rec := pedirAdmin(t, rotas, "/personagem", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d", rec.Code)
	}
	rec := pedirAdmin(t, rotas, "/personagem", jogador)
	var resp struct {
		Ficha      map[string]any `json:"ficha"`
		RecebidaEm *time.Time     `json:"recebida_em"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Ficha["nome"] != "Beau Ferry" || !resp.RecebidaEm.Equal(quando) {
		t.Fatalf("ficha do jogador: %d %s", rec.Code, rec.Body)
	}
	// O admin não tem personagem com esse nome: não vê a ficha de ninguém.
	rec = pedirAdmin(t, rotas, "/personagem", admin)
	if rec.Code != http.StatusOK || string(rec.Body.Bytes()) == "" || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Ficha != nil {
		t.Errorf("admin viu ficha alheia: %s", rec.Body)
	}

	ComPonte(ponteFalsa{err: errors.New("disco")})(h)
	if rec := pedirAdmin(t, h.Rotas(), "/personagem", jogador); rec.Code != http.StatusInternalServerError {
		t.Errorf("erro de leitura: %d", rec.Code)
	}
}

func TestRankingRecebeEventosDoMod(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rk := &rankingFalso{}
	ComRanking(rk, abrirStore(t))(h)
	ComPonte(ponteFalsa{dados: ponte.Dados{
		Eventos: []ranking.EventoJogo{{T: 1, Jogador: "Corvo", Tipo: "morte_srv", Alvo: "npc"}},
		Resumos: map[string]ranking.FotoResumo{"Corvo": {GuardouBase: 30}},
	}})(h)
	jogador := criarSessao(t, usuarios, "jogador", false)
	if rec := pedirAdmin(t, h.Rotas(), "/ranking", jogador); rec.Code != http.StatusOK {
		t.Fatalf("ranking: %d", rec.Code)
	}
	e := rk.extras[len(rk.extras)-1]
	if len(e.Eventos) != 1 || e.Fotos["Corvo"].GuardouBase != 30 {
		t.Errorf("extras = %+v", e)
	}
	// Erro ao ler o mod não derruba o ranking.
	ComPonte(ponteFalsa{err: errors.New("disco")})(h)
	if rec := pedirAdmin(t, h.Rotas(), "/ranking", jogador); rec.Code != http.StatusOK {
		t.Errorf("ranking com erro no mod: %d", rec.Code)
	}
}

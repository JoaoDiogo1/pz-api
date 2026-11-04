package http

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ponte"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
)

// rankingComMedalhas: "jogador" tem uma condecoração e uma trilha; "Corvo", só a patente.
type rankingComMedalhas struct{}

func (rankingComMedalhas) Ler(time.Time, ranking.Extras) (ranking.Ranking, error) {
	return ranking.Ranking{Jogadores: []ranking.Jogador{
		{Nome: "jogador", Patente: ranking.Patente{Nome: "Batedor"},
			Condecoracoes: []ranking.Condecoracao{{ID: 1, Medalha: "heroico:olho-de-aguia", Nome: "Olho de Águia", Raridade: ranking.RaridadeComum}},
			Trilhas:       []ranking.Trilha{{ID: "matador", Nome: "Matador", Nivel: 1, NomeNivel: "Bronze"}}},
		{Nome: "Corvo", Patente: ranking.Patente{Nome: "Novato"}},
	}}, nil
}

func TestTagsDoJogo(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	jogador := criarSessao(t, usuarios, "jogador", false)
	admin := criarSessao(t, usuarios, "admin", true)
	if rec := pedirAdmin(t, h.Rotas(), "/tags", jogador); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sem ranking: %d", rec.Code)
	}
	ComRanking(rankingComMedalhas{}, abrirStore(t))(h)
	rotas := h.Rotas()

	var resp respostaTags
	rec := pedirAdmin(t, rotas, "/tags", jogador)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil {
		t.Fatalf("GET /tags: %d %s", rec.Code, rec.Body)
	}
	if resp.Escolha != "auto" || resp.Mostrando == nil || resp.Mostrando.ID != "condecoracao:heroico:olho-de-aguia" || len(resp.Opcoes) != 3 {
		t.Errorf("tags = %+v", resp)
	}

	// O jogador escolhe uma que tem; não uma que não tem; nem a de outro.
	if rec := postar(t, rotas, "/servidor/tag", `{"tag":"trilha:matador"}`, jogador); rec.Code != http.StatusOK {
		t.Fatalf("escolher: %d %s", rec.Code, rec.Body)
	}
	if rec := postar(t, rotas, "/servidor/tag", `{"tag":"trilha:chef"}`, jogador); rec.Code != http.StatusBadRequest {
		t.Errorf("tag não conquistada: %d", rec.Code)
	}
	if rec := postar(t, rotas, "/servidor/tag", `{"jogador":"Corvo","tag":"patente"}`, jogador); rec.Code != http.StatusForbidden {
		t.Errorf("tag de outro: %d", rec.Code)
	}
	if rec := pedirAdmin(t, rotas, "/tags?jogador=Corvo", jogador); rec.Code != http.StatusForbidden {
		t.Errorf("ver tag de outro: %d", rec.Code)
	}
	rec = pedirAdmin(t, rotas, "/tags", jogador)
	if json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Escolha != "trilha:matador" || resp.Mostrando.Texto != "Matador Bronze" {
		t.Errorf("depois de escolher = %+v", resp)
	}

	// O admin escolhe a de qualquer um; jogador fora do ranking = 404.
	if rec := postar(t, rotas, "/servidor/tag", `{"jogador":"corvo","tag":"patente"}`, admin); rec.Code != http.StatusOK {
		t.Errorf("admin escolhe: %d %s", rec.Code, rec.Body)
	}
	if rec := pedirAdmin(t, rotas, "/tags", admin); rec.Code != http.StatusNotFound {
		t.Errorf("admin sem personagem: %d", rec.Code)
	}
	if rec := postar(t, rotas, "/servidor/tag", `{"tag":"auto"}`, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d", rec.Code)
	}

	// O arquivo do mod sai com as duas escolhas.
	pasta := t.TempDir()
	ctx, cancelar := context.WithCancel(context.Background())
	pronto := make(chan struct{})
	go func() { h.ExportarParaOJogo(ctx, pasta, time.Hour); close(pronto) }()
	var dados []byte
	for i := 0; i < 100; i++ {
		if d, err := os.ReadFile(filepath.Join(pasta, ponte.ArquivoPainel)); err == nil {
			dados = d
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancelar()
	<-pronto
	for _, quero := range []string{"T|Corvo|Novato|", "T|jogador|Matador Bronze|"} {
		if !strings.Contains(string(dados), quero) {
			t.Errorf("arquivo do mod sem %q:\n%s", quero, dados)
		}
	}
}

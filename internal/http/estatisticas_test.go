package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

type leitorEstatisticasFalso struct {
	relatorio estatisticas.Relatorio
	ok        bool
}

func (l leitorEstatisticasFalso) Atual() (estatisticas.Relatorio, bool) {
	return l.relatorio, l.ok
}

// pedirEstatisticas monta os handlers com um banco temporário e faz a
// requisição pelas rotas de verdade (passando pelo RequerAutenticacao).
func pedirEstatisticas(t *testing.T, metodo string, comLogin bool, opcoes ...Opcao) *httptest.ResponseRecorder {
	t.Helper()

	s, err := store.Open(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatalf("criar tabelas: %v", err)
	}
	usuarios := auth.NewGerenciadorUsuarios(s)

	req := httptest.NewRequest(metodo, "/estatisticas", nil)
	if comLogin {
		req.AddCookie(criarSessao(t, usuarios, "ana", false))
	}
	rec := httptest.NewRecorder()
	NewHandlers(nil, usuarios, opcoes...).Rotas().ServeHTTP(rec, req)
	return rec
}

func TestEstatisticasSemLogin(t *testing.T) {
	rec := pedirEstatisticas(t, http.MethodGet, false,
		ComEstatisticas(leitorEstatisticasFalso{ok: true}))

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, queria %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestEstatisticasNaoConfiguradas(t *testing.T) {
	rec := pedirEstatisticas(t, http.MethodGet, true)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(rec.Body.String(), "não configuradas") {
		t.Errorf("corpo = %q, queria a mensagem de não configuradas", rec.Body.String())
	}
}

func TestEstatisticasAindaSemDados(t *testing.T) {
	rec := pedirEstatisticas(t, http.MethodGet, true,
		ComEstatisticas(leitorEstatisticasFalso{ok: false}))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, queria %d", rec.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(rec.Body.String(), "ainda não disponíveis") {
		t.Errorf("corpo = %q, queria a mensagem de ainda não disponíveis", rec.Body.String())
	}
}

func TestEstatisticasComDados(t *testing.T) {
	relatorio := estatisticas.Relatorio{
		Estatisticas: estatisticas.Estatisticas{
			Jogadores: []estatisticas.ResumoJogador{
				{Jogador: "Diogo", Sessoes: 2, MinutosJogados: 150, Online: true},
			},
			TotalSessoes:   2,
			PicoSimultaneo: 1,
			CalculadoAte:   time.Date(2026, 10, 13, 22, 30, 0, 0, time.UTC),
		},
		EventosLidos:      3,
		LinhasDescartadas: 1,
		Atualizado:        false,
	}
	rec := pedirEstatisticas(t, http.MethodGet, true,
		ComEstatisticas(leitorEstatisticasFalso{relatorio: relatorio, ok: true}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, queria %d; corpo: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
		t.Errorf("Content-Type = %q, queria application/json", tipo)
	}

	// Nomes de campo escritos à mão: é o contrato que o painel vai ler.
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v", err)
	}
	for _, campo := range []string{"jogadores", "total_sessoes", "pico_simultaneo", "calculado_ate", "eventos_lidos", "linhas_descartadas", "atualizado"} {
		if _, existe := corpo[campo]; !existe {
			t.Errorf("campo %q ausente no JSON: %s", campo, rec.Body.String())
		}
	}
	if corpo["atualizado"] != false {
		t.Errorf("atualizado = %v, queria false", corpo["atualizado"])
	}
	jogadores, _ := corpo["jogadores"].([]any)
	if len(jogadores) != 1 {
		t.Fatalf("jogadores = %v, queria 1", corpo["jogadores"])
	}
	primeiro, _ := jogadores[0].(map[string]any)
	if primeiro["jogador"] != "Diogo" || primeiro["minutos_jogados"] != float64(150) {
		t.Errorf("primeiro jogador = %v, queria Diogo com 150 minutos", primeiro)
	}
}

func TestEstatisticasMetodoErrado(t *testing.T) {
	rec := pedirEstatisticas(t, http.MethodPost, true,
		ComEstatisticas(leitorEstatisticasFalso{ok: true}))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, queria %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// O serviço real precisa servir como leitor; se a assinatura de Atual mudar,
// isto para de compilar.
var _ LeitorEstatisticas = (*estatisticas.Servico)(nil)

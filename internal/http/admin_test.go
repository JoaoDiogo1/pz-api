package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/custos"
	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	"github.com/JoaoDiogo1/pz-api/internal/logjogo"
	"github.com/JoaoDiogo1/pz-api/internal/maquina"
)

type saudeFalsa struct{ err error }

func (s saudeFalsa) Ler() (maquina.Saude, error) {
	return maquina.Saude{CPUPercent: 38.5, Nucleos: 4, MemTotal: 16 << 30}, s.err
}

type executorFalso struct{ recebido string }

func (e *executorFalso) Executar(ctx context.Context, comando string) (string, error) {
	e.recebido = comando
	return "Status: active 177.45.10.2\n", nil
}

type eventosFalsos struct {
	mu     sync.Mutex
	linhas []string
}

func (e *eventosFalsos) Registrar(quem, tipo, detalhe string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.linhas = append(e.linhas, quem+"|"+tipo)
}

func (e *eventosFalsos) Listar(ctx context.Context, limite int) ([]eventos.Evento, error) {
	return []eventos.Evento{{ID: 1, Quem: "vigia", Tipo: eventos.TipoDesligar}}, nil
}

type gastoFalso struct{ err error }

func (g gastoFalso) Atual(ctx context.Context) (custos.Gasto, error) {
	return custos.Gasto{Mes: "2026-10", Valor: 3.42, Moeda: "USD", Limite: 10}, g.err
}

func pedirAdmin(t *testing.T, rotas http.Handler, caminho string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, caminho, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	rotas.ServeHTTP(rec, req)
	return rec
}

func TestRotasDeAdminSoParaAdmin(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rotas := h.Rotas()
	jogador := criarSessao(t, usuarios, "jogador", false)

	for _, caminho := range []string{"/admin/diagnostico", "/admin/diagnostico/firewall", "/admin/log-jogo", "/admin/eventos", "/admin/gasto"} {
		if rec := pedirAdmin(t, rotas, caminho, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s sem login: %d, esperava 401", caminho, rec.Code)
		}
		if rec := pedirAdmin(t, rotas, caminho, jogador); rec.Code != http.StatusForbidden {
			t.Errorf("%s como jogador: %d, esperava 403", caminho, rec.Code)
		}
	}
}

func TestRotasDeAdminSemConfiguracaoDao503(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rotas := h.Rotas()
	admin := criarSessao(t, usuarios, "admin", true)
	for _, caminho := range []string{"/admin/diagnostico", "/admin/diagnostico/firewall", "/admin/log-jogo", "/admin/eventos", "/admin/gasto"} {
		if rec := pedirAdmin(t, rotas, caminho, admin); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: %d, esperava 503", caminho, rec.Code)
		}
	}
}

func TestSaudeDaMaquinaParaTodosOsLogados(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	rotas := h.Rotas()
	jogador := criarSessao(t, usuarios, "jogador", false)

	if rec := pedirAdmin(t, rotas, "/maquina", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d, esperava 401", rec.Code)
	}
	if rec := pedirAdmin(t, rotas, "/maquina", jogador); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("jogador, sem leitor configurado: %d, esperava 503", rec.Code)
	}

	ComSaude(saudeFalsa{})(h)
	rotas = h.Rotas()
	rec := pedirAdmin(t, rotas, "/maquina", jogador)
	var s maquina.Saude
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &s) != nil || s.Nucleos != 4 {
		t.Errorf("jogador: status %d, corpo %s", rec.Code, rec.Body)
	}
	if rec := pedirAdmin(t, rotas, "/admin/saude", jogador); rec.Code == http.StatusOK {
		t.Errorf("/admin/saude ainda responde 200; a rota mudou para /maquina")
	}
}

func TestPainelDeAdminConfigurado(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	exec := &executorFalso{}
	evs := &eventosFalsos{}
	caminhoLog := filepath.Join(t.TempDir(), "server-console.txt")
	if err := os.WriteFile(caminhoLog, []byte("LOG : SERVER STARTED\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, o := range []Opcao{ComSaude(saudeFalsa{}), ComDiagnostico(exec), ComLogJogo(logjogo.New(caminhoLog)), ComEventos(evs), ComGasto(gastoFalso{})} {
		o(h)
	}
	rotas := h.Rotas()
	admin := criarSessao(t, usuarios, "admin", true)

	t.Run("saude", func(t *testing.T) {
		rec := pedirAdmin(t, rotas, "/maquina", admin)
		var s maquina.Saude
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &s) != nil || s.Nucleos != 4 {
			t.Errorf("status %d, corpo %s", rec.Code, rec.Body)
		}
	})

	t.Run("diagnostico roda o comando fixo e mascara", func(t *testing.T) {
		rec := pedirAdmin(t, rotas, "/admin/diagnostico/firewall", admin)
		if rec.Code != http.StatusOK || exec.recebido != "ufw status numbered" {
			t.Fatalf("status %d, rodou %q", rec.Code, exec.recebido)
		}
		if strings.Contains(rec.Body.String(), "177.45.10.2") || !strings.Contains(rec.Body.String(), "IP-OCULTO") {
			t.Errorf("saída sem máscara: %s", rec.Body)
		}
	})

	t.Run("diagnostico com id fora da lista", func(t *testing.T) {
		if rec := pedirAdmin(t, rotas, "/admin/diagnostico/reboot", admin); rec.Code != http.StatusNotFound {
			t.Errorf("status %d, esperava 404", rec.Code)
		}
	})

	t.Run("lista de diagnosticos", func(t *testing.T) {
		rec := pedirAdmin(t, rotas, "/admin/diagnostico", admin)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":"firewall"`) {
			t.Errorf("status %d, corpo %s", rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "comando\"") {
			t.Error("a lista não deve expor o campo interno do comando")
		}
	})

	t.Run("log do jogo", func(t *testing.T) {
		rec := pedirAdmin(t, rotas, "/admin/log-jogo?desde=0", admin)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SERVER STARTED") {
			t.Errorf("status %d, corpo %s", rec.Code, rec.Body)
		}
		if rec := pedirAdmin(t, rotas, "/admin/log-jogo?desde=abc", admin); rec.Code != http.StatusBadRequest {
			t.Errorf("desde inválido: %d", rec.Code)
		}
	})

	t.Run("eventos", func(t *testing.T) {
		if rec := pedirAdmin(t, rotas, "/admin/eventos?limite=10", admin); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "vigia") {
			t.Errorf("status %d, corpo %s", rec.Code, rec.Body)
		}
		for _, limite := range []string{"0", "201", "x"} {
			if rec := pedirAdmin(t, rotas, "/admin/eventos?limite="+limite, admin); rec.Code != http.StatusBadRequest {
				t.Errorf("limite %s: %d, esperava 400", limite, rec.Code)
			}
		}
	})

	t.Run("gasto", func(t *testing.T) {
		if rec := pedirAdmin(t, rotas, "/admin/gasto", admin); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "3.42") {
			t.Errorf("status %d, corpo %s", rec.Code, rec.Body)
		}
	})

	t.Run("ligar e desligar anotam quem pediu", func(t *testing.T) {
		for _, caminho := range []string{"/servidor/ligar", "/servidor/desligar"} {
			req := httptest.NewRequest(http.MethodPost, caminho, nil)
			req.AddCookie(admin)
			rotas.ServeHTTP(httptest.NewRecorder(), req)
		}
		time.Sleep(10 * time.Millisecond)
		evs.mu.Lock()
		defer evs.mu.Unlock()
		junto := strings.Join(evs.linhas, ",")
		if !strings.Contains(junto, "admin|ligar") || !strings.Contains(junto, "admin|desligar") {
			t.Errorf("anotações = %q", evs.linhas)
		}
	})
}

func TestGastoComErroDa502(t *testing.T) {
	h, usuarios := montarHandlersDeTeste(t)
	ComGasto(gastoFalso{err: errors.New("AccessDenied")})(h)
	rec := pedirAdmin(t, h.Rotas(), "/admin/gasto", criarSessao(t, usuarios, "admin", true))
	if rec.Code != http.StatusBadGateway {
		t.Errorf("status %d, esperava 502", rec.Code)
	}
}

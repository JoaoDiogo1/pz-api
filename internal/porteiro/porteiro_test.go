package porteiro

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/JoaoDiogo1/pz-api/internal/limite"
	"github.com/JoaoDiogo1/pz-api/internal/origem"
)

const senhaCerta = "senha-do-admin"

// hashDeTeste usa o custo mínimo do bcrypt para os testes ficarem rápidos.
var hashDeTeste, _ = bcrypt.GenerateFromPassword([]byte(senhaCerta), bcrypt.MinCost)

// instanciaFalsa responde o estado montado pelo teste e conta os Ligar.
type instanciaFalsa struct {
	mu         sync.Mutex
	estado     string
	erroEstado error
	erroLigar  error
	ligou      int
}

func (i *instanciaFalsa) EstadoDaInstancia(ctx context.Context) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.estado, i.erroEstado
}

func (i *instanciaFalsa) Ligar(ctx context.Context) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.erroLigar != nil {
		return i.erroLigar
	}
	i.ligou++
	i.estado = "pending"
	return nil
}

func montar(t *testing.T, estado string) (*Porteiro, *instanciaFalsa) {
	t.Helper()
	inst := &instanciaFalsa{estado: estado}
	p, err := New(inst, hashDeTeste)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.esperaErro = 0
	return p, inst
}

func pedirPagina(p *Porteiro, caminho string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	p.Rotas().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, caminho, nil))
	return rec
}

func ligar(p *Porteiro, senha string) *httptest.ResponseRecorder {
	corpo := url.Values{"senha": {senha}}.Encode()
	req := httptest.NewRequest(http.MethodPost, "/porteiro/ligar", strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	p.Rotas().ServeHTTP(rec, req)
	return rec
}

func TestPaginaComServidorDesligado(t *testing.T) {
	p, _ := montar(t, "stopped")

	for _, caminho := range []string{"/", "/docs", "/status"} {
		rec := pedirPagina(p, caminho)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, queria 200", caminho, rec.Code)
		}
		corpo := rec.Body.String()
		if !strings.Contains(corpo, `name="senha"`) || !strings.Contains(corpo, "Servidor desligado") {
			t.Errorf("%s: a página não tem o formulário de ligar", caminho)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: Cache-Control = %q, queria no-store", caminho, rec.Header().Get("Cache-Control"))
		}
	}
}

func TestPaginaConformeOEstado(t *testing.T) {
	casos := []struct {
		estado, quer string
	}{
		{"pending", "Ligando o servidor"},
		{"running", "Ligando o servidor"},
		{"stopping", "Desligando"},
		{"terminated", "Estado inesperado"},
	}
	for _, c := range casos {
		p, _ := montar(t, c.estado)
		corpo := pedirPagina(p, "/").Body.String()
		if !strings.Contains(corpo, c.quer) {
			t.Errorf("estado %s: página sem %q", c.estado, c.quer)
		}
		if strings.Contains(corpo, `name="senha"`) {
			t.Errorf("estado %s: mostrou o formulário, mas só dá para ligar desligado", c.estado)
		}
		if !strings.Contains(corpo, `http-equiv="refresh"`) {
			t.Errorf("estado %s: a página deveria se atualizar sozinha", c.estado)
		}
	}
}

func TestPaginaSemRespostaDaAWS(t *testing.T) {
	p, inst := montar(t, "")
	inst.erroEstado = errors.New("sem rede")

	if rec := pedirPagina(p, "/"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, queria 503", rec.Code)
	}
}

func TestLigarComSenhaCerta(t *testing.T) {
	p, inst := montar(t, "stopped")

	rec := ligar(p, senhaCerta)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("status = %d, Location = %q; queria 303 para /", rec.Code, rec.Header().Get("Location"))
	}
	if inst.ligou != 1 {
		t.Errorf("ligou = %d, queria 1", inst.ligou)
	}

	// Depois do redirecionamento, a página já mostra "Ligando".
	if corpo := pedirPagina(p, "/").Body.String(); !strings.Contains(corpo, "Ligando o servidor") {
		t.Error("depois de ligar, a página não mostrou Ligando")
	}
}

func TestLigarComSenhaErrada(t *testing.T) {
	p, inst := montar(t, "stopped")

	for _, senha := range []string{"", "senha-errada", senhaCerta + " "} {
		rec := ligar(p, senha)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("senha %q: status = %d, queria 401", senha, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Senha incorreta.") {
			t.Errorf("senha %q: faltou o aviso de senha incorreta", senha)
		}
	}
	if inst.ligou != 0 {
		t.Errorf("ligou = %d com senha errada, queria 0", inst.ligou)
	}
}

func TestSenhaErradaEsperaAntesDeResponder(t *testing.T) {
	p, _ := montar(t, "stopped")
	p.esperaErro = 50 * time.Millisecond

	inicio := time.Now()
	ligar(p, "chute")
	if demorou := time.Since(inicio); demorou < 50*time.Millisecond {
		t.Errorf("respondeu em %s; a senha errada deveria esperar %s", demorou, p.esperaErro)
	}
}

func TestLigarSoComOServidorDesligado(t *testing.T) {
	for _, estado := range []string{"pending", "running", "stopping"} {
		p, inst := montar(t, estado)
		if rec := ligar(p, senhaCerta); rec.Code != http.StatusConflict {
			t.Errorf("estado %s: status = %d, queria 409", estado, rec.Code)
		}
		if inst.ligou != 0 {
			t.Errorf("estado %s: ligou = %d, queria 0", estado, inst.ligou)
		}
	}
}

func TestLigarRecusadoPelaAWS(t *testing.T) {
	p, inst := montar(t, "stopped")
	inst.erroLigar = errors.New("cota de vCPU")

	rec := ligar(p, senhaCerta)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "recusou") {
		t.Errorf("status = %d; queria 502 com o aviso de recusa", rec.Code)
	}
}

func TestCorpoGrandeDemaisERecusado(t *testing.T) {
	p, inst := montar(t, "stopped")

	rec := ligar(p, strings.Repeat("x", 2*limiteCorpo))
	if rec.Code != http.StatusBadRequest || inst.ligou != 0 {
		t.Errorf("status = %d, ligou = %d; queria 400 e 0", rec.Code, inst.ligou)
	}
}

func ligarDoIP(p *Porteiro, ip, senha string) *httptest.ResponseRecorder {
	corpo := url.Values{"senha": {senha}}.Encode()
	req := httptest.NewRequest(http.MethodPost, "/porteiro/ligar", strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = ip
	rec := httptest.NewRecorder()
	p.Rotas().ServeHTTP(rec, req)
	return rec
}

func TestSenhaErradaDemaisBloqueiaOIP(t *testing.T) {
	inst := &instanciaFalsa{estado: "stopped"}
	p, err := New(inst, hashDeTeste, ComLimite(limite.New(2, 15*time.Minute)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.esperaErro = 0

	ligarDoIP(p, "203.0.113.7", "chute-1")
	ligarDoIP(p, "203.0.113.7", "chute-2")

	// Bloqueado: nem a senha certa liga até a janela acabar.
	rec := ligarDoIP(p, "203.0.113.7", senhaCerta)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, queria 429", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Tente de novo em 15 min.") {
		t.Error("faltou o aviso com o tempo de espera")
	}
	if rec.Header().Get("Retry-After") != "900" {
		t.Errorf("Retry-After = %q, queria 900", rec.Header().Get("Retry-After"))
	}
	if inst.ligou != 0 {
		t.Fatalf("ligou = %d bloqueado, queria 0", inst.ligou)
	}

	// Outro IP (o admin em outra rede) liga normalmente.
	if rec := ligarDoIP(p, "198.51.100.4", senhaCerta); rec.Code != http.StatusSeeOther {
		t.Fatalf("outro IP: status = %d, queria 303", rec.Code)
	}
}

func TestSenhaCertaZeraAsTentativas(t *testing.T) {
	inst := &instanciaFalsa{estado: "running"}
	p, err := New(inst, hashDeTeste, ComLimite(limite.New(2, 15*time.Minute)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.esperaErro = 0

	ligarDoIP(p, "203.0.113.7", "chute")
	ligarDoIP(p, "203.0.113.7", senhaCerta) // 409 (já ligada), mas a senha confere
	ligarDoIP(p, "203.0.113.7", "chute")
	if rec := ligarDoIP(p, "203.0.113.7", senhaCerta); rec.Code == http.StatusTooManyRequests {
		t.Fatal("a senha certa devia ter zerado a contagem")
	}
}

func TestComSegredoRecusaAcessoDireto(t *testing.T) {
	segredo := "segredo-de-teste-com-mais-de-32-caracteres"
	p, err := New(&instanciaFalsa{estado: "stopped"}, hashDeTeste, ComSegredoOrigem(segredo))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	direto := httptest.NewRecorder()
	p.Rotas().ServeHTTP(direto, httptest.NewRequest(http.MethodGet, "/", nil))
	if direto.Code != http.StatusForbidden {
		t.Fatalf("sem o cabeçalho: status = %d, queria 403", direto.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(origem.Cabecalho, segredo)
	peloCloudFront := httptest.NewRecorder()
	p.Rotas().ServeHTTP(peloCloudFront, req)
	if peloCloudFront.Code != http.StatusOK {
		t.Fatalf("com o cabeçalho: status = %d, queria 200", peloCloudFront.Code)
	}
}

func TestFundoDaPaginaEmbutido(t *testing.T) {
	p, _ := montar(t, "stopped")
	for caminho, tipo := range map[string]string{"/porteiro/fundo.gif": "image/gif", "/porteiro/fundo.png": "image/png"} {
		rec := pedirPagina(p, caminho)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != tipo || rec.Body.Len() < 1000 {
			t.Errorf("%s: status %d, tipo %q, %d bytes", caminho, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len())
		}
	}
	if corpo := pedirPagina(p, "/").Body.String(); !strings.Contains(corpo, "/porteiro/fundo.gif") || !strings.Contains(corpo, "/porteiro/fundo.png") {
		t.Error("a página não usa a cena de fundo")
	}
}

func TestFundosDoHorario(t *testing.T) {
	p, _ := montar(t, "stopped")
	for _, clima := range climas {
		for ext, tipo := range map[string]string{"gif": "image/gif", "png": "image/png"} {
			caminho := "/porteiro/fundos/hora-" + clima + "." + ext
			rec := pedirPagina(p, caminho)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != tipo || rec.Body.Len() < 500 {
				t.Errorf("%s: status %d, tipo %q, %d bytes", caminho, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len())
			}
		}
	}
	// Só as cenas do horário; nada de passear pela pasta embutida.
	for _, caminho := range []string{"/porteiro/fundos/cidade.gif", "/porteiro/fundos/hora-lua.gif", "/porteiro/fundos/hora-noite.svg", "/porteiro/fundos/..%2Fporteiro.go"} {
		rec := pedirPagina(p, caminho)
		if rec.Code == http.StatusOK && strings.HasPrefix(rec.Header().Get("Content-Type"), "image/") {
			t.Errorf("%s devia ser recusado, veio %d %q", caminho, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	corpo := pedirPagina(p, "/").Body.String()
	for _, trecho := range []string{`data-clima`, `html[data-clima="noite"] .cena`, `/porteiro/fundos/hora-noite.gif`, `/porteiro/fundos/hora-neve.png`} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("a página não tem %q", trecho)
		}
	}
}

func TestNewRecusaHashInvalido(t *testing.T) {
	if _, err := New(&instanciaFalsa{}, []byte(senhaCerta)); err == nil {
		t.Error("New aceitou a senha em texto puro no lugar do hash")
	}
}

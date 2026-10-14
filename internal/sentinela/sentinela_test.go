package sentinela

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var agora = time.Date(2026, 10, 14, 3, 0, 0, 0, time.UTC)

type maquinaFalsa struct {
	estado string
	inicio time.Time
	err    error
}

func (m maquinaFalsa) EstadoEInicio(ctx context.Context) (string, time.Time, error) {
	return m.estado, m.inicio, m.err
}

type apiFalsa struct {
	viva      bool
	perguntou bool
}

func (a *apiFalsa) APIViva(ctx context.Context) bool {
	a.perguntou = true
	return a.viva
}

type desligadorFalso struct {
	err     error
	chamado int
}

func (d *desligadorFalso) DesligarComBackup(ctx context.Context) error {
	d.chamado++
	return d.err
}

// ligadaHa monta uma sentinela com a máquina ligada há d e a API como pedido.
func ligadaHa(d time.Duration, viva bool) (*Sentinela, *apiFalsa, *desligadorFalso) {
	api := &apiFalsa{viva: viva}
	des := &desligadorFalso{}
	s := New(maquinaFalsa{estado: "running", inicio: agora.Add(-d)}, api, des, time.Hour, 6*time.Hour)
	s.agora = func() time.Time { return agora }
	return s, api, des
}

func TestMaquinaDesligadaNaoFazNada(t *testing.T) {
	api, des := &apiFalsa{}, &desligadorFalso{}
	s := New(maquinaFalsa{estado: "stopped"}, api, des, time.Hour, 6*time.Hour)

	r, err := s.Verificar(context.Background())
	if err != nil || r.Situacao != "maquina stopped" {
		t.Errorf("r = %+v, err = %v; queria \"maquina stopped\" sem erro", r, err)
	}
	if api.perguntou || des.chamado != 0 {
		t.Error("com a máquina desligada não devia perguntar à API nem desligar")
	}
}

func TestAPIRespondendoNaoFazNada(t *testing.T) {
	s, _, des := ligadaHa(10*time.Hour, true)

	r, err := s.Verificar(context.Background())
	if err != nil || r.Situacao != "api respondendo" || r.LigadaHa != "10h0m0s" {
		t.Errorf("r = %+v, err = %v", r, err)
	}
	if des.chamado != 0 {
		t.Error("com a API viva, quem desliga é o vigia, não a sentinela")
	}
}

func TestAPICaladaLogoDepoisDeLigarEstaSubindo(t *testing.T) {
	s, _, des := ligadaHa(20*time.Minute, false)

	r, err := s.Verificar(context.Background())
	if err != nil || r.Situacao != "api ainda subindo" || des.chamado != 0 {
		t.Errorf("r = %+v, err = %v, desligou = %d", r, err, des.chamado)
	}
}

func TestAPICaladaHaHorasAvisa(t *testing.T) {
	for _, d := range []time.Duration{time.Hour, 3 * time.Hour, 6*time.Hour - time.Minute} {
		s, _, des := ligadaHa(d, false)
		r, err := s.Verificar(context.Background())
		if !errors.Is(err, ErrAPISemResposta) || r.Situacao != "api sem resposta" {
			t.Errorf("ligada há %s: r = %+v, err = %v; queria o aviso", d, r, err)
		}
		if des.chamado != 0 {
			t.Errorf("ligada há %s: desligou antes do prazo", d)
		}
	}
}

func TestAPICaladaHaMuitasHorasDesligaComBackup(t *testing.T) {
	s, _, des := ligadaHa(6*time.Hour, false)

	r, err := s.Verificar(context.Background())
	if !errors.Is(err, ErrDesligouPorSeguranca) || r.Situacao != "desligada por seguranca" || des.chamado != 1 {
		t.Errorf("r = %+v, err = %v, desligou = %d", r, err, des.chamado)
	}
}

func TestFalhaAoDesligarAvisa(t *testing.T) {
	s, _, des := ligadaHa(8*time.Hour, false)
	des.err = errors.New("backup não confirmado")

	r, err := s.Verificar(context.Background())
	if !errors.Is(err, ErrAPISemResposta) || !strings.Contains(err.Error(), "backup não confirmado") || r.Situacao != "falha ao desligar" {
		t.Errorf("r = %+v, err = %v", r, err)
	}
}

func TestErroDaAWSAvisa(t *testing.T) {
	s := New(maquinaFalsa{err: errors.New("credencial")}, &apiFalsa{}, &desligadorFalso{}, time.Hour, 6*time.Hour)
	if _, err := s.Verificar(context.Background()); err == nil {
		t.Error("um erro ao consultar a máquina precisa virar aviso")
	}
}

// servidorSaude sobe um servidor HTTPS de teste que responde /saude.
func servidorSaude(t *testing.T, status int, corpo string) SaudeHTTP {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/saude" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		io.WriteString(w, corpo)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return SaudeHTTP{Dominio: u.Host, Cliente: srv.Client()}
}

func TestSaudeHTTP(t *testing.T) {
	casos := []struct {
		nome   string
		status int
		corpo  string
		viva   bool
	}{
		{"API respondendo", http.StatusOK, `{"ok":true}`, true},
		{"porteiro no lugar da API", http.StatusOK, `<!doctype html><h1>Ligando o servidor</h1>`, false},
		{"ok falso", http.StatusOK, `{"ok":false}`, false},
		{"erro do CloudFront", http.StatusBadGateway, `{"ok":true}`, false},
	}
	for _, c := range casos {
		s := servidorSaude(t, c.status, c.corpo)
		if viva := s.APIViva(context.Background()); viva != c.viva {
			t.Errorf("%s: APIViva = %v, queria %v", c.nome, viva, c.viva)
		}
	}
}

func TestSaudeHTTPSemServidor(t *testing.T) {
	s := SaudeHTTP{Dominio: "127.0.0.1:1", Cliente: &http.Client{Timeout: time.Second}}
	if s.APIViva(context.Background()) {
		t.Error("sem servidor, a API não pode estar viva")
	}
}

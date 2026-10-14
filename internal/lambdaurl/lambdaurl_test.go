package lambdaurl

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"
)

// runtimeFalsa imita a Runtime API da Lambda: entrega os eventos da fila e
// guarda o que chega em /response e /error.
type runtimeFalsa struct {
	mu        sync.Mutex
	eventos   []string
	prazoMs   string
	respostas map[string][]byte // caminho → corpo recebido
	chegou    chan string
}

func novaRuntime(eventos ...string) (*runtimeFalsa, string, func()) {
	rt := &runtimeFalsa{eventos: eventos, respostas: map[string][]byte{}, chegou: make(chan string, 10)}
	srv := httptest.NewServer(rt)
	u, _ := url.Parse(srv.URL)
	return rt, u.Host, srv.Close
}

func (rt *runtimeFalsa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == versaoAPI+"next" {
		rt.mu.Lock()
		if len(rt.eventos) == 0 {
			rt.mu.Unlock()
			<-r.Context().Done() // fila vazia: espera, como a Lambda de verdade
			return
		}
		evento := rt.eventos[0]
		rt.eventos = rt.eventos[1:]
		id := fmt.Sprintf("pedido-%d", len(rt.respostas)+1)
		prazo := rt.prazoMs
		rt.mu.Unlock()

		w.Header().Set("Lambda-Runtime-Aws-Request-Id", id)
		if prazo != "" {
			w.Header().Set("Lambda-Runtime-Deadline-Ms", prazo)
		}
		io.WriteString(w, evento)
		return
	}

	corpo, _ := io.ReadAll(r.Body)
	rt.mu.Lock()
	rt.respostas[r.URL.Path] = corpo
	rt.mu.Unlock()
	w.WriteHeader(http.StatusAccepted)
	rt.chegou <- r.URL.Path
}

// rodar serve até chegar uma resposta e devolve o caminho e o corpo dela.
func rodar(t *testing.T, rt *runtimeFalsa, api string, h http.Handler) (string, []byte) {
	t.Helper()
	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan error, 1)
	go func() { terminou <- Servir(ctx, api, h) }()

	var caminho string
	select {
	case caminho = <-rt.chegou:
	case <-time.After(3 * time.Second):
		t.Fatal("nenhuma resposta chegou à Runtime API")
	}
	cancelar()
	if err := <-terminou; err != nil {
		t.Fatalf("Servir: %v", err)
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return caminho, rt.respostas[caminho]
}

func evento(t *testing.T, e map[string]any) string {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestServirRespondeOPedido(t *testing.T) {
	rt, api, fechar := novaRuntime(evento(t, map[string]any{
		"rawPath":        "/ola",
		"rawQueryString": "x=1",
		"cookies":        []string{"a=1", "b=2"},
		"headers":        map[string]string{"host": "porteiro.exemplo", "accept": "text/html"},
		"requestContext": map[string]any{"http": map[string]string{"method": "GET", "sourceIp": "203.0.113.9"}},
	}))
	defer fechar()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Add("Set-Cookie", "sessao=abc")
		w.Header().Add("Vary", "Accept")
		w.Header().Add("Vary", "Cookie")
		w.WriteHeader(http.StatusTeapot)
		fmt.Fprintf(w, "%s %s x=%s host=%s cookie=%s ip=%s", r.Method, r.URL.Path, r.URL.Query().Get("x"), r.Host, r.Header.Get("Cookie"), r.RemoteAddr)
	})

	caminho, corpo := rodar(t, rt, api, h)
	if caminho != versaoAPI+"pedido-1/response" {
		t.Fatalf("resposta foi para %q", caminho)
	}
	var r Resposta
	if err := json.Unmarshal(corpo, &r); err != nil {
		t.Fatalf("resposta não é JSON: %v\n%s", err, corpo)
	}
	quer := "GET /ola x=1 host=porteiro.exemplo cookie=a=1; b=2 ip=203.0.113.9"
	if r.StatusCode != http.StatusTeapot || r.Body != quer || r.IsBase64Encoded {
		t.Errorf("resposta = %+v\nqueria status 418 e corpo %q", r, quer)
	}
	if r.Headers["content-type"] != "text/plain" || r.Headers["vary"] != "Accept, Cookie" {
		t.Errorf("cabeçalhos = %v", r.Headers)
	}
	if len(r.Cookies) != 1 || r.Cookies[0] != "sessao=abc" || r.Headers["set-cookie"] != "" {
		t.Errorf("Set-Cookie deveria ir em cookies: cookies = %v, headers = %v", r.Cookies, r.Headers)
	}
}

func TestServirPostComCorpoEmBase64(t *testing.T) {
	rt, api, fechar := novaRuntime(evento(t, map[string]any{
		"rawPath":         "/porteiro/ligar",
		"headers":         map[string]string{"content-type": "application/x-www-form-urlencoded"},
		"body":            base64.StdEncoding.EncodeToString([]byte("senha=segredo")),
		"isBase64Encoded": true,
		"requestContext":  map[string]any{"http": map[string]string{"method": "POST"}},
	}))
	defer fechar()

	var recebida string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recebida = r.PostFormValue("senha")
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	_, corpo := rodar(t, rt, api, h)
	var r Resposta
	json.Unmarshal(corpo, &r)
	if recebida != "segredo" {
		t.Errorf("senha recebida = %q, queria segredo", recebida)
	}
	if r.StatusCode != http.StatusSeeOther || r.Headers["location"] != "/" {
		t.Errorf("resposta = %+v, queria 303 para /", r)
	}
}

func TestEventoInvalidoVaiParaErro(t *testing.T) {
	rt, api, fechar := novaRuntime(`{isto não é json`)
	defer fechar()

	chamou := false
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { chamou = true })

	caminho, corpo := rodar(t, rt, api, h)
	if caminho != versaoAPI+"pedido-1/error" {
		t.Errorf("foi para %q, queria o endereço de erro", caminho)
	}
	if chamou {
		t.Error("o handler não devia ser chamado com evento inválido")
	}
	var e map[string]string
	if json.Unmarshal(corpo, &e); e["errorType"] != "EventoInvalido" {
		t.Errorf("erro = %s", corpo)
	}
}

func TestPedidoUsaOPrazoDaLambda(t *testing.T) {
	rt, api, fechar := novaRuntime(evento(t, map[string]any{
		"rawPath":        "/",
		"requestContext": map[string]any{"http": map[string]string{"method": "GET"}},
	}))
	defer fechar()
	prazo := time.Now().Add(5 * time.Second).Truncate(time.Millisecond)
	rt.prazoMs = strconv.FormatInt(prazo.UnixMilli(), 10)

	var visto time.Time
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto, _ = r.Context().Deadline()
	})
	rodar(t, rt, api, h)
	if !visto.Equal(prazo) {
		t.Errorf("prazo no pedido = %v, queria %v", visto, prazo)
	}
}

func TestParaRespostaComCorpoBinario(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Write([]byte{0xff, 0xfe, 0x00})

	r := ParaResposta(rec)
	if !r.IsBase64Encoded || r.Body != base64.StdEncoding.EncodeToString([]byte{0xff, 0xfe, 0x00}) {
		t.Errorf("resposta = %+v, queria o corpo em base64", r)
	}
}

func TestServirParaComOContext(t *testing.T) {
	_, api, fechar := novaRuntime() // sem eventos: fica esperando
	defer fechar()

	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan error, 1)
	go func() { terminou <- Servir(ctx, api, http.NotFoundHandler()) }()
	time.Sleep(20 * time.Millisecond)
	cancelar()
	select {
	case err := <-terminou:
		if err != nil {
			t.Errorf("Servir devolveu %v, queria nil ao cancelar", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Servir não parou depois de cancelar o context")
	}
}

func TestServirEventosDevolveOResultado(t *testing.T) {
	rt, api, fechar := novaRuntime(`{"origem":"agendador"}`)
	defer fechar()

	var recebido string
	m := func(ctx context.Context, evento []byte) (any, error) {
		recebido = string(evento)
		return map[string]string{"situacao": "ok"}, nil
	}

	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan error, 1)
	go func() { terminou <- ServirEventos(ctx, api, m) }()
	caminho := <-rt.chegou
	cancelar()
	<-terminou

	if recebido != `{"origem":"agendador"}` {
		t.Errorf("evento recebido = %s", recebido)
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if caminho != versaoAPI+"pedido-1/response" || string(rt.respostas[caminho]) != `{"situacao":"ok"}` {
		t.Errorf("foi para %q com %s", caminho, rt.respostas[caminho])
	}
}

func TestServirEventosComErroVaiParaErro(t *testing.T) {
	rt, api, fechar := novaRuntime(`{}`)
	defer fechar()

	m := func(ctx context.Context, evento []byte) (any, error) {
		return nil, errors.New("a API não responde")
	}

	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan error, 1)
	go func() { terminou <- ServirEventos(ctx, api, m) }()
	caminho := <-rt.chegou
	cancelar()
	<-terminou

	rt.mu.Lock()
	defer rt.mu.Unlock()
	var e map[string]string
	json.Unmarshal(rt.respostas[caminho], &e)
	if caminho != versaoAPI+"pedido-1/error" || e["errorType"] != "ErroDaFuncao" || e["errorMessage"] != "a API não responde" {
		t.Errorf("foi para %q com %v", caminho, e)
	}
}

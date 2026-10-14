// Package lambdaurl roda um http.Handler comum como função Lambda chamada
// por uma Function URL (ou pelo CloudFront na frente dela).
//
// Em vez da biblioteca aws-lambda-go, conversa direto com a Runtime API da
// Lambda, que é só HTTP: pede o próximo evento, transforma em http.Request,
// passa pelo handler e devolve a resposta. São três chamadas documentadas;
// assim o projeto não ganha dependência nova.
package lambdaurl

import (
	"bytes"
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
	"strings"
	"time"
	"unicode/utf8"
)

const versaoAPI = "/2018-06-01/runtime/invocation/"

// Evento é o pedido que chega da Function URL (formato 2.0), só com os
// campos que usamos.
type Evento struct {
	RawPath         string            `json:"rawPath"`
	RawQueryString  string            `json:"rawQueryString"`
	Cookies         []string          `json:"cookies"`
	Headers         map[string]string `json:"headers"`
	Body            string            `json:"body"`
	IsBase64Encoded bool              `json:"isBase64Encoded"`
	RequestContext  struct {
		DomainName string `json:"domainName"`
		HTTP       struct {
			Method   string `json:"method"`
			SourceIP string `json:"sourceIp"`
		} `json:"http"`
	} `json:"requestContext"`
}

// Resposta é o que a Function URL espera de volta.
type Resposta struct {
	StatusCode      int               `json:"statusCode"`
	Headers         map[string]string `json:"headers,omitempty"`
	Cookies         []string          `json:"cookies,omitempty"`
	Body            string            `json:"body"`
	IsBase64Encoded bool              `json:"isBase64Encoded"`
}

// ManipuladorEvento recebe o evento cru da Lambda e devolve o que vira a
// resposta (em JSON). Um erro vira uma falha da execução, que a AWS conta na
// métrica Errors (e pode disparar um alarme).
type ManipuladorEvento func(ctx context.Context, evento []byte) (any, error)

// ErroComTipo deixa escolher o errorType que a AWS registra.
type ErroComTipo struct {
	Tipo string
	Err  error
}

func (e *ErroComTipo) Error() string { return e.Err.Error() }
func (e *ErroComTipo) Unwrap() error { return e.Err }

// Servir atende os pedidos da Function URL com o handler HTTP até o context
// acabar. api é o valor da variável AWS_LAMBDA_RUNTIME_API (host:porta).
func Servir(ctx context.Context, api string, h http.Handler) error {
	return ServirEventos(ctx, api, func(ctx context.Context, corpo []byte) (any, error) {
		var evento Evento
		if err := json.Unmarshal(corpo, &evento); err != nil {
			return nil, &ErroComTipo{Tipo: "EventoInvalido", Err: fmt.Errorf("evento inválido: %w", err)}
		}
		req, err := ParaPedido(ctx, evento)
		if err != nil {
			return nil, &ErroComTipo{Tipo: "EventoInvalido", Err: err}
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return ParaResposta(rec), nil
	})
}

// ServirEventos atende eventos de qualquer origem (agendador, Function URL...)
// com o manipulador, até o context acabar.
func ServirEventos(ctx context.Context, api string, m ManipuladorEvento) error {
	cliente := &http.Client{} // sem prazo: o "próximo evento" espera o tempo que for
	for {
		if err := atenderUm(ctx, cliente, api, m); err != nil {
			if ctx.Err() != nil {
				return nil // a Lambda (ou o teste) mandou parar
			}
			return err
		}
	}
}

// atenderUm pede um evento, roda o manipulador e manda a resposta (ou o erro).
func atenderUm(ctx context.Context, cliente *http.Client, api string, m ManipuladorEvento) error {
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco(api, "next"), nil)
	if err != nil {
		return err
	}
	resp, err := cliente.Do(pedido)
	if err != nil {
		return fmt.Errorf("pedir o próximo evento: %w", err)
	}
	corpo, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("ler o próximo evento: %w", err)
	}
	id := resp.Header.Get("Lambda-Runtime-Aws-Request-Id")
	if id == "" {
		return fmt.Errorf("evento sem Lambda-Runtime-Aws-Request-Id (status %d)", resp.StatusCode)
	}

	ctxPedido, cancelar := contextoComPrazo(ctx, resp.Header.Get("Lambda-Runtime-Deadline-Ms"))
	defer cancelar()

	resultado, err := m(ctxPedido, corpo)
	if err != nil {
		tipo := "ErroDaFuncao"
		var comTipo *ErroComTipo
		if errors.As(err, &comTipo) {
			tipo = comTipo.Tipo
		}
		return enviar(ctx, cliente, endereco(api, id+"/error"), map[string]string{
			"errorMessage": err.Error(),
			"errorType":    tipo,
		})
	}
	return enviar(ctx, cliente, endereco(api, id+"/response"), resultado)
}

// ParaPedido monta o http.Request a partir do evento da Function URL.
func ParaPedido(ctx context.Context, e Evento) (*http.Request, error) {
	corpo := []byte(e.Body)
	if e.IsBase64Encoded {
		decodificado, err := base64.StdEncoding.DecodeString(e.Body)
		if err != nil {
			return nil, fmt.Errorf("corpo em base64 inválido: %w", err)
		}
		corpo = decodificado
	}

	caminho := e.RawPath
	if caminho == "" {
		caminho = "/"
	}
	alvo := &url.URL{Path: caminho, RawQuery: e.RawQueryString}
	req, err := http.NewRequestWithContext(ctx, e.RequestContext.HTTP.Method, alvo.String(), bytes.NewReader(corpo))
	if err != nil {
		return nil, fmt.Errorf("montar o pedido: %w", err)
	}
	for nome, valor := range e.Headers {
		req.Header.Set(nome, valor)
	}
	if len(e.Cookies) > 0 {
		req.Header.Set("Cookie", strings.Join(e.Cookies, "; "))
	}
	req.Host = e.RequestContext.DomainName
	if h := e.Headers["host"]; h != "" {
		req.Host = h
	}
	req.RemoteAddr = e.RequestContext.HTTP.SourceIP
	return req, nil
}

// ParaResposta converte o que o handler escreveu no formato da Function URL.
// Set-Cookie vai em Cookies; os outros cabeçalhos repetidos são juntados.
func ParaResposta(rec *httptest.ResponseRecorder) Resposta {
	r := Resposta{StatusCode: rec.Code, Headers: map[string]string{}}
	for nome, valores := range rec.Header() {
		if http.CanonicalHeaderKey(nome) == "Set-Cookie" {
			r.Cookies = append(r.Cookies, valores...)
			continue
		}
		r.Headers[strings.ToLower(nome)] = strings.Join(valores, ", ")
	}
	corpo := rec.Body.Bytes()
	if utf8.Valid(corpo) {
		r.Body = string(corpo)
	} else {
		r.Body = base64.StdEncoding.EncodeToString(corpo)
		r.IsBase64Encoded = true
	}
	return r
}

// endereco monta a URL da Runtime API sem escrever o esquema à mão.
func endereco(api, sufixo string) string {
	u := url.URL{Scheme: "http", Host: api, Path: versaoAPI + sufixo}
	return u.String()
}

// contextoComPrazo usa o prazo que a Lambda informa (milissegundos Unix).
func contextoComPrazo(ctx context.Context, prazoMs string) (context.Context, context.CancelFunc) {
	ms, err := strconv.ParseInt(prazoMs, 10, 64)
	if err != nil || ms <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, time.UnixMilli(ms))
}

func enviar(ctx context.Context, cliente *http.Client, destino string, conteudo any) error {
	corpo, err := json.Marshal(conteudo)
	if err != nil {
		return err
	}
	pedido, err := http.NewRequestWithContext(ctx, http.MethodPost, destino, bytes.NewReader(corpo))
	if err != nil {
		return err
	}
	pedido.Header.Set("Content-Type", "application/json")
	resp, err := cliente.Do(pedido)
	if err != nil {
		return fmt.Errorf("enviar para a Runtime API: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("a Runtime API respondeu %d em %s", resp.StatusCode, destino)
	}
	return nil
}

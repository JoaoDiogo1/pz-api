// Package sentinela é a rede de segurança do desligamento automático. Roda
// como Lambda algumas vezes por dia, de fora da máquina do jogo, e cobre o caso
// em que a API (e com ela o vigia de ociosidade) caiu com a máquina ligada.
//
// Como sem a API não dá para saber quem está jogando, ela é cautelosa: primeiro
// só avisa; desliga (com backup) apenas depois de muitas horas.
package sentinela

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	// ErrAPISemResposta: a máquina está ligada e a API não responde. Volta como
	// erro de propósito: a Lambda falha e o alarme manda e-mail.
	ErrAPISemResposta = errors.New("a máquina do jogo está ligada e a API não responde")
	// ErrDesligouPorSeguranca: a sentinela desligou a máquina (com backup).
	ErrDesligouPorSeguranca = errors.New("a API não respondia há horas: a máquina foi desligada com backup pela sentinela")
)

// Maquina diz o estado da máquina do jogo e desde quando ela está ligada.
type Maquina interface {
	EstadoEInicio(ctx context.Context) (estado string, ligadaDesde time.Time, err error)
}

// VerificadorAPI diz se a API está de pé.
type VerificadorAPI interface {
	APIViva(ctx context.Context) bool
}

// Desligador desliga a máquina pelo caminho seguro (backup confirmado).
type Desligador interface {
	DesligarComBackup(ctx context.Context) error
}

// Relatorio é o resumo de cada verificação (vai para o log da Lambda).
type Relatorio struct {
	Situacao string `json:"situacao"`
	LigadaHa string `json:"ligada_ha,omitempty"`
}

// Sentinela junta as três peças e as regras de tempo.
type Sentinela struct {
	maquina        Maquina
	api            VerificadorAPI
	desligador     Desligador
	alertaDepois   time.Duration
	desligarDepois time.Duration
	agora          func() time.Time
}

// New cria a sentinela. Com a API calada, avisa depois de alertaDepois de
// máquina ligada e desliga depois de desligarDepois.
func New(m Maquina, a VerificadorAPI, d Desligador, alertaDepois, desligarDepois time.Duration) *Sentinela {
	return &Sentinela{maquina: m, api: a, desligador: d, alertaDepois: alertaDepois, desligarDepois: desligarDepois, agora: time.Now}
}

// Verificar faz uma ronda. Erro = algo que precisa da atenção do admin.
func (s *Sentinela) Verificar(ctx context.Context) (Relatorio, error) {
	estado, inicio, err := s.maquina.EstadoEInicio(ctx)
	if err != nil {
		return Relatorio{Situacao: "sem resposta da AWS"}, fmt.Errorf("consultar a máquina: %w", err)
	}
	if estado != "running" {
		return Relatorio{Situacao: "maquina " + estado}, nil
	}

	ligadaHa := s.agora().Sub(inicio).Round(time.Minute)
	r := Relatorio{LigadaHa: ligadaHa.String()}

	if s.api.APIViva(ctx) {
		r.Situacao = "api respondendo" // o vigia de ociosidade cuida do resto
		return r, nil
	}

	switch {
	case ligadaHa < s.alertaDepois:
		r.Situacao = "api ainda subindo"
		return r, nil
	case ligadaHa < s.desligarDepois:
		r.Situacao = "api sem resposta"
		return r, ErrAPISemResposta
	}

	if err := s.desligador.DesligarComBackup(ctx); err != nil {
		r.Situacao = "falha ao desligar"
		return r, fmt.Errorf("%w; e o desligamento falhou: %v", ErrAPISemResposta, err)
	}
	r.Situacao = "desligada por seguranca"
	return r, ErrDesligouPorSeguranca
}

// SaudeHTTP pergunta à rota /saude da API, pelo CloudFront. Se a API caiu, o
// CloudFront mostra o porteiro (HTML), e isso conta como "não respondeu".
type SaudeHTTP struct {
	Dominio string // ex.: xxxx.cloudfront.net
	Cliente *http.Client
}

// APIViva só diz true para 200 com {"ok": true}.
func (s SaudeHTTP) APIViva(ctx context.Context) bool {
	endereco := url.URL{Scheme: "https", Host: s.Dominio, Path: "/saude"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco.String(), nil)
	if err != nil {
		return false
	}
	resp, err := s.Cliente.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}

	var corpo struct {
		OK bool `json:"ok"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024)).Decode(&corpo); err != nil {
		return false
	}
	return corpo.OK
}

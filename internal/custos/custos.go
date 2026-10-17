// Package custos mostra quanto a conta da AWS gastou no mês e a previsão até
// o fim do mês, pelo Cost Explorer.
//
// A API do Cost Explorer COBRA por chamada (US$ 0,01 cada). Por isso a
// resposta fica guardada num arquivo e só é consultada de novo depois de 24
// horas (ou quando vira o mês): mesmo com a máquina ligando e desligando todo
// dia, são no máximo duas chamadas por dia (gasto + previsão).
package custos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// Validade da resposta guardada.
const Validade = 24 * time.Hour

// Consulta é o que o serviço precisa do Cost Explorer (o adaptador da AWS,
// ou um de mentira no modo demonstração e nos testes).
type Consulta interface {
	// Gasto de inicio (inclusive) até fim (exclusive), e a moeda.
	Gasto(ctx context.Context, inicio, fim time.Time) (float64, string, error)
	// Previsão de inicio (hoje) até fim (exclusive).
	Previsao(ctx context.Context, inicio, fim time.Time) (float64, error)
}

// Gasto é o que o painel mostra.
type Gasto struct {
	Mes          string    `json:"mes"` // "2026-10"
	Valor        float64   `json:"valor"`
	Previsao     *float64  `json:"previsao"` // nil quando a AWS ainda não tem dados para prever
	Moeda        string    `json:"moeda"`
	Limite       float64   `json:"limite"` // o teto do AWS Budgets
	ConsultadoEm time.Time `json:"consultado_em"`
	Aviso        string    `json:"aviso,omitempty"` // ex.: a consulta nova falhou, mostrando a guardada
}

// Servico guarda a última consulta e decide quando perguntar de novo.
type Servico struct {
	consulta Consulta
	arquivo  string
	limite   float64
	agora    func() time.Time

	mu     sync.Mutex
	ultimo *Gasto
}

// New cria o serviço. arquivo é onde a resposta fica guardada entre um
// reinício e outro da API; limite é o teto do Budgets, só para exibir.
func New(c Consulta, arquivo string, limite float64) *Servico {
	s := &Servico{consulta: c, arquivo: arquivo, limite: limite, agora: time.Now}
	s.ultimo = s.lerArquivo()
	return s
}

// Atual devolve o gasto, consultando a AWS só se o guardado venceu.
func (s *Servico) Atual(ctx context.Context) (Gasto, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	agora := s.agora().UTC()
	mes := agora.Format("2006-01")
	if s.ultimo != nil && s.ultimo.Mes == mes && agora.Sub(s.ultimo.ConsultadoEm) < Validade {
		g := *s.ultimo
		g.Limite = s.limite
		return g, nil
	}

	novo, err := s.consultar(ctx, agora)
	if err != nil {
		if s.ultimo != nil {
			g := *s.ultimo
			g.Limite = s.limite
			g.Aviso = "não deu para atualizar agora; mostrando a consulta anterior"
			log.Printf("custos: %v (mostrando a consulta de %s)", err, s.ultimo.ConsultadoEm.Format(time.RFC3339))
			return g, nil
		}
		return Gasto{}, err
	}
	s.ultimo = &novo
	s.gravarArquivo(novo)
	return novo, nil
}

func (s *Servico) consultar(ctx context.Context, agora time.Time) (Gasto, error) {
	hoje := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC)
	inicioMes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
	proximoMes := inicioMes.AddDate(0, 1, 0)

	g := Gasto{Mes: agora.Format("2006-01"), Moeda: "USD", Limite: s.limite, ConsultadoEm: agora}

	// Gasto até ontem (o de hoje ainda está sendo apurado pela AWS). No dia 1
	// não há dia fechado: começa em zero sem gastar uma chamada.
	if hoje.After(inicioMes) {
		valor, moeda, err := s.consulta.Gasto(ctx, inicioMes, hoje)
		if err != nil {
			return Gasto{}, fmt.Errorf("consultar o gasto do mês: %w", err)
		}
		g.Valor = arredondar(valor)
		if moeda != "" {
			g.Moeda = moeda
		}
	}

	// Previsão de hoje até o fim do mês, somada ao que já foi gasto. Falhar
	// aqui não é grave: com pouco histórico, a AWS se recusa a prever.
	if resto, err := s.consulta.Previsao(ctx, hoje, proximoMes); err == nil {
		p := arredondar(g.Valor + resto)
		g.Previsao = &p
	} else {
		log.Printf("custos: sem previsão: %v", err)
	}
	return g, nil
}

func arredondar(v float64) float64 { return float64(int64(v*100+0.5)) / 100 }

func (s *Servico) lerArquivo() *Gasto {
	if s.arquivo == "" {
		return nil
	}
	dados, err := os.ReadFile(s.arquivo)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("custos: ler %s: %v", s.arquivo, err)
		}
		return nil
	}
	var g Gasto
	if err := json.Unmarshal(dados, &g); err != nil {
		log.Printf("custos: %s ilegível, ignorando: %v", s.arquivo, err)
		return nil
	}
	return &g
}

func (s *Servico) gravarArquivo(g Gasto) {
	if s.arquivo == "" {
		return
	}
	dados, _ := json.Marshal(g)
	if err := os.WriteFile(s.arquivo, dados, 0o600); err != nil {
		log.Printf("custos: guardar %s: %v", s.arquivo, err)
	}
}

package custos

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

// CostExplorer é o adaptador real. O cliente precisa ser da região
// us-east-1, onde a API do Cost Explorer mora.
type CostExplorer struct{ cliente *costexplorer.Client }

// NewCostExplorer embrulha o cliente da AWS.
func NewCostExplorer(c *costexplorer.Client) *CostExplorer { return &CostExplorer{cliente: c} }

func intervalo(inicio, fim time.Time) *types.DateInterval {
	return &types.DateInterval{
		Start: awssdk.String(inicio.Format("2006-01-02")),
		End:   awssdk.String(fim.Format("2006-01-02")),
	}
}

// Gasto soma o custo "sem descontos" (UnblendedCost) do período.
func (c *CostExplorer) Gasto(ctx context.Context, inicio, fim time.Time) (float64, string, error) {
	out, err := c.cliente.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod:  intervalo(inicio, fim),
		Granularity: types.GranularityMonthly,
		Metrics:     []string{"UnblendedCost"},
	})
	if err != nil {
		return 0, "", err
	}
	var total float64
	moeda := ""
	for _, r := range out.ResultsByTime {
		m, ok := r.Total["UnblendedCost"]
		if !ok || m.Amount == nil {
			continue
		}
		v, err := strconv.ParseFloat(*m.Amount, 64)
		if err != nil {
			return 0, "", fmt.Errorf("valor inválido do Cost Explorer: %q", *m.Amount)
		}
		total += v
		moeda = awssdk.ToString(m.Unit)
	}
	return total, moeda, nil
}

// Previsao pede a previsão do período (a AWS só aceita início de hoje em diante).
func (c *CostExplorer) Previsao(ctx context.Context, inicio, fim time.Time) (float64, error) {
	if !fim.After(inicio) {
		return 0, errors.New("período vazio")
	}
	out, err := c.cliente.GetCostForecast(ctx, &costexplorer.GetCostForecastInput{
		TimePeriod:  intervalo(inicio, fim),
		Granularity: types.GranularityMonthly,
		Metric:      types.MetricUnblendedCost,
	})
	if err != nil {
		return 0, err
	}
	if out.Total == nil || out.Total.Amount == nil {
		return 0, errors.New("previsão vazia")
	}
	return strconv.ParseFloat(*out.Total.Amount, 64)
}

// Demonstracao devolve valores de mentira (modo PZ_DEMO).
type Demonstracao struct{}

func (Demonstracao) Gasto(context.Context, time.Time, time.Time) (float64, string, error) {
	return 3.42, "USD", nil
}

func (Demonstracao) Previsao(context.Context, time.Time, time.Time) (float64, error) {
	return 4.15, nil
}

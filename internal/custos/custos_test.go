package custos

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

type consultaFalsa struct {
	chamadasGasto, chamadasPrevisao int
	inicio, fim                     time.Time
	errGasto, errPrevisao           error
}

func (c *consultaFalsa) Gasto(ctx context.Context, inicio, fim time.Time) (float64, string, error) {
	c.chamadasGasto++
	c.inicio, c.fim = inicio, fim
	return 2.004, "USD", c.errGasto
}

func (c *consultaFalsa) Previsao(ctx context.Context, inicio, fim time.Time) (float64, error) {
	c.chamadasPrevisao++
	return 1.5, c.errPrevisao
}

func novo(t *testing.T, c Consulta, agora time.Time) (*Servico, *time.Time) {
	t.Helper()
	relogio := agora
	s := New(c, filepath.Join(t.TempDir(), "gasto.json"), 10)
	s.agora = func() time.Time { return relogio }
	return s, &relogio
}

func TestConsultaUmaVezPorDia(t *testing.T) {
	c := &consultaFalsa{}
	s, relogio := novo(t, c, time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC))

	g, err := s.Atual(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if g.Valor != 2 || g.Previsao == nil || *g.Previsao != 3.5 || g.Limite != 10 || g.Mes != "2026-10" {
		t.Fatalf("gasto = %+v", g)
	}
	if c.inicio.Format("2006-01-02") != "2026-10-01" || c.fim.Format("2006-01-02") != "2026-10-16" {
		t.Errorf("período = %s a %s (esperava do dia 1 até hoje, sem incluir hoje)", c.inicio, c.fim)
	}

	*relogio = relogio.Add(23 * time.Hour)
	s.Atual(context.Background())
	if c.chamadasGasto != 1 {
		t.Fatalf("consultou %d vezes em menos de 24 h", c.chamadasGasto)
	}

	*relogio = relogio.Add(2 * time.Hour)
	s.Atual(context.Background())
	if c.chamadasGasto != 2 {
		t.Fatalf("não consultou de novo depois de 24 h (chamadas: %d)", c.chamadasGasto)
	}
}

func TestGuardadoSobreviveAoReinicio(t *testing.T) {
	c := &consultaFalsa{}
	arquivo := filepath.Join(t.TempDir(), "gasto.json")
	agora := time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC)

	s1 := New(c, arquivo, 10)
	s1.agora = func() time.Time { return agora }
	s1.Atual(context.Background())

	s2 := New(c, arquivo, 10) // a API reiniciou (a máquina ligou de novo)
	s2.agora = func() time.Time { return agora.Add(3 * time.Hour) }
	g, err := s2.Atual(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if c.chamadasGasto != 1 || g.Valor != 2 {
		t.Errorf("chamadas = %d, gasto = %+v (devia usar o arquivo)", c.chamadasGasto, g)
	}
}

func TestViradaDoMesConsultaDeNovo(t *testing.T) {
	c := &consultaFalsa{}
	s, relogio := novo(t, c, time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC))
	s.Atual(context.Background())
	*relogio = time.Date(2026, 11, 1, 1, 0, 0, 0, time.UTC)
	g, _ := s.Atual(context.Background())
	if g.Mes != "2026-11" {
		t.Fatalf("mês = %s", g.Mes)
	}
	if c.chamadasGasto != 1 {
		t.Errorf("no dia 1 não há dia fechado: não devia chamar o Gasto (chamadas: %d)", c.chamadasGasto)
	}
	if g.Valor != 0 || g.Previsao == nil || *g.Previsao != 1.5 {
		t.Errorf("gasto do dia 1 = %+v", g)
	}
}

func TestSemPrevisaoNaoEErro(t *testing.T) {
	c := &consultaFalsa{errPrevisao: errors.New("DataUnavailableException")}
	s, _ := novo(t, c, time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC))
	g, err := s.Atual(context.Background())
	if err != nil || g.Previsao != nil {
		t.Errorf("gasto = %+v, err = %v", g, err)
	}
}

func TestFalhaUsaOGuardadoComAviso(t *testing.T) {
	c := &consultaFalsa{}
	s, relogio := novo(t, c, time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC))
	s.Atual(context.Background())

	c.errGasto = errors.New("AccessDenied")
	*relogio = relogio.Add(25 * time.Hour)
	g, err := s.Atual(context.Background())
	if err != nil || g.Aviso == "" || g.Valor != 2 {
		t.Errorf("gasto = %+v, err = %v", g, err)
	}
}

func TestFalhaSemNadaGuardadoEErro(t *testing.T) {
	s, _ := novo(t, &consultaFalsa{errGasto: errors.New("AccessDenied")}, time.Date(2026, 10, 16, 21, 0, 0, 0, time.UTC))
	if _, err := s.Atual(context.Background()); err == nil {
		t.Error("esperava erro")
	}
}

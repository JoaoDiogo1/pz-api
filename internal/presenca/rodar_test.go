package presenca

import (
	"context"
	"slices"
	"testing"
	"time"
)

// consultorSinalizador avisa, por um canal, a cada consulta recebida. Não
// altera estado depois de criado, então é seguro usá-lo de várias goroutines.
type consultorSinalizador struct {
	chamadas  chan struct{}
	jogadores []string
}

func (f *consultorSinalizador) ListarJogadores(ctx context.Context) ([]string, error) {
	select {
	case f.chamadas <- struct{}{}:
	default: // canal cheio: ninguém está olhando, não trava a consulta
	}
	return f.jogadores, nil
}

func novoSinalizador() *consultorSinalizador {
	return &consultorSinalizador{chamadas: make(chan struct{}, 100), jogadores: []string{"Diogo"}}
}

// esperarConsultas lê n sinais do canal ou falha o teste se demorar demais.
func esperarConsultas(t *testing.T, f *consultorSinalizador, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-f.chamadas:
		case <-time.After(2 * time.Second):
			t.Fatalf("só %d consultas em 2s, esperava %d", i, n)
		}
	}
}

func TestRodarConsultaLogoAoIniciar(t *testing.T) {
	falso := novoSinalizador()
	c := NewColetor(falso)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// Intervalo de 1 hora: se vier uma consulta, foi a imediata, não a do ticker.
	go c.Rodar(ctx, time.Hour)

	esperarConsultas(t, falso, 1)
}

func TestRodarRepeteEPara(t *testing.T) {
	falso := novoSinalizador()
	c := NewColetor(falso)
	ctx, cancel := context.WithCancel(t.Context())

	terminou := make(chan struct{})
	go func() {
		c.Rodar(ctx, 5*time.Millisecond)
		close(terminou)
	}()

	esperarConsultas(t, falso, 3) // a imediata + duas do ticker

	cancel()
	select {
	case <-terminou:
	case <-time.After(2 * time.Second):
		t.Fatal("Rodar não parou depois do cancel")
	}

	// Rodar já voltou, então nenhuma atualização está em andamento: ler é seguro.
	got := c.Atual()
	if !got.Disponivel || !slices.Equal(got.Jogadores, []string{"Diogo"}) {
		t.Errorf("foto final = %+v, want disponível com [Diogo]", got)
	}
}

func TestRodarComIntervaloInvalidoNaoEntraEmPanico(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // já cancelado: Rodar consulta uma vez e sai

	c := NewColetor(&consultorFalso{})
	c.Rodar(ctx, 0) // com time.NewTicker(0) isto daria panic
}

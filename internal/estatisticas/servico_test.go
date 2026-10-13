package estatisticas

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// fonteFalsa devolve, a cada chamada, a próxima resposta da fila.
type fonteFalsa struct {
	respostas []respostaFalsa
	chamadas  chan struct{}
}

type respostaFalsa struct {
	texto     string
	validoAte time.Time
	err       error
}

func (f *fonteFalsa) LerLog(ctx context.Context) (string, time.Time, error) {
	if f.chamadas != nil {
		select {
		case f.chamadas <- struct{}{}:
		default:
		}
	}
	if len(f.respostas) == 0 {
		return "", time.Time{}, errors.New("sem resposta configurada")
	}
	r := f.respostas[0]
	if len(f.respostas) > 1 {
		f.respostas = f.respostas[1:]
	}
	return r.texto, r.validoAte, r.err
}

var logDeExemplo = strings.Join([]string{
	`[13-10-26 20:00:00.000] 765 "Diogo" fully connected (1,1,0).`,
	`[13-10-26 21:00:00.000] 766 "Pedro" fully connected (1,1,0).`,
	`[13-10-26 22:00:00.000] 765 "Diogo" disconnected player (1,1,0).`,
	`[99-99-26 22:10:00.000] 767 "Bugado" fully connected (1,1,0).`,
}, "\n")

func TestServicoAntesDaPrimeiraLeitura(t *testing.T) {
	s := NewServico(&fonteFalsa{}, time.UTC)

	if _, ok := s.Atual(); ok {
		t.Error("ok = true antes de qualquer leitura")
	}
}

func TestServicoAtualizarComSucesso(t *testing.T) {
	ate := time.Date(2026, 10, 13, 22, 30, 0, 0, time.UTC)
	s := NewServico(&fonteFalsa{respostas: []respostaFalsa{{texto: logDeExemplo, validoAte: ate}}}, time.UTC)

	if err := s.Atualizar(context.Background()); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	rel, ok := s.Atual()
	if !ok || !rel.Atualizado {
		t.Fatalf("ok = %v, atualizado = %v, queria true e true", ok, rel.Atualizado)
	}
	if rel.EventosLidos != 3 || rel.LinhasDescartadas != 1 {
		t.Errorf("eventos = %d, descartadas = %d, queria 3 e 1", rel.EventosLidos, rel.LinhasDescartadas)
	}
	if !rel.CalculadoAte.Equal(ate) {
		t.Errorf("calculado até = %v, queria %v", rel.CalculadoAte, ate)
	}
	pedro := resumo(t, rel.Estatisticas, "Pedro")
	if !pedro.Online || pedro.MinutosJogados != 90 {
		t.Errorf("Pedro: online = %v, minutos = %d, queria true e 90 (até o validoAte)", pedro.Online, pedro.MinutosJogados)
	}
}

func TestServicoFalhaDepoisDeSucessoMantemDados(t *testing.T) {
	ate := time.Date(2026, 10, 13, 22, 30, 0, 0, time.UTC)
	s := NewServico(&fonteFalsa{respostas: []respostaFalsa{
		{texto: logDeExemplo, validoAte: ate},
		{err: errors.New("instância desligada")},
	}}, time.UTC)

	if err := s.Atualizar(context.Background()); err != nil {
		t.Fatalf("primeira leitura: %v", err)
	}
	if err := s.Atualizar(context.Background()); err == nil {
		t.Fatal("segunda leitura deveria falhar")
	}

	rel, ok := s.Atual()
	if !ok {
		t.Fatal("ok = false; os dados da primeira leitura deveriam continuar")
	}
	if rel.Atualizado {
		t.Error("atualizado = true depois de uma falha")
	}
	if len(rel.Jogadores) != 2 {
		t.Errorf("jogadores = %d, queria 2 (dados anteriores)", len(rel.Jogadores))
	}
}

func TestServicoFalhaNaPrimeiraLeitura(t *testing.T) {
	s := NewServico(&fonteFalsa{respostas: []respostaFalsa{{err: errors.New("sem acesso")}}}, time.UTC)

	if err := s.Atualizar(context.Background()); err == nil {
		t.Fatal("erro = nil, queria erro")
	}
	if _, ok := s.Atual(); ok {
		t.Error("ok = true sem nenhuma leitura bem-sucedida")
	}
}

func TestServicoAtualDevolveCopia(t *testing.T) {
	ate := time.Date(2026, 10, 13, 22, 30, 0, 0, time.UTC)
	s := NewServico(&fonteFalsa{respostas: []respostaFalsa{{texto: logDeExemplo, validoAte: ate}}}, time.UTC)
	if err := s.Atualizar(context.Background()); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	rel, _ := s.Atual()
	rel.Jogadores[0].Jogador = "alterado por fora"

	outra, _ := s.Atual()
	if outra.Jogadores[0].Jogador == "alterado por fora" {
		t.Error("Atual devolveu a lista interna, não uma cópia")
	}
}

func TestServicoRodarAtualizaEParaComContext(t *testing.T) {
	fonte := &fonteFalsa{
		respostas: []respostaFalsa{{texto: logDeExemplo, validoAte: time.Now()}},
		chamadas:  make(chan struct{}, 1),
	}
	s := NewServico(fonte, time.UTC)

	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan struct{})
	go func() {
		s.Rodar(ctx, time.Hour)
		close(terminou)
	}()

	select {
	case <-fonte.chamadas:
	case <-time.After(2 * time.Second):
		t.Fatal("Rodar não leu o log logo no início")
	}

	cancelar()
	select {
	case <-terminou:
	case <-time.After(2 * time.Second):
		t.Fatal("Rodar não parou depois de cancelar o context")
	}

	if _, ok := s.Atual(); !ok {
		t.Error("ok = false depois da primeira leitura do Rodar")
	}
}

func TestServicoLogIlegivelMantemDados(t *testing.T) {
	ate := time.Date(2026, 10, 13, 22, 30, 0, 0, time.UTC)
	linhaGigante := strings.Repeat("x", 100_000) // passa do limite de linha do bufio.Scanner
	s := NewServico(&fonteFalsa{respostas: []respostaFalsa{
		{texto: logDeExemplo, validoAte: ate},
		{texto: linhaGigante, validoAte: ate},
	}}, time.UTC)

	if err := s.Atualizar(context.Background()); err != nil {
		t.Fatalf("primeira leitura: %v", err)
	}
	if err := s.Atualizar(context.Background()); err == nil {
		t.Fatal("segunda leitura deveria falhar com a linha gigante")
	}

	rel, ok := s.Atual()
	if !ok || rel.Atualizado || len(rel.Jogadores) != 2 {
		t.Errorf("ok = %v, atualizado = %v, jogadores = %d; queria true, false, 2", ok, rel.Atualizado, len(rel.Jogadores))
	}
}

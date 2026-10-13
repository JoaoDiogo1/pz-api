package demo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestJogadoresSoComOJogoAtivo(t *testing.T) {
	instancia := NewInstancia(demoraCurta)
	remoto := NewRemoto(instancia, demoraCurta, demoraCurta)
	j := NewJogadores(remoto, "Diogo", "Pedro")

	if _, err := j.ListarJogadores(context.Background()); !errors.Is(err, ErrJogoParado) {
		t.Fatalf("com tudo desligado: erro = %v, queria ErrJogoParado", err)
	}

	instancia.Ligar(context.Background())
	time.Sleep(2 * demoraCurta)
	executar(t, remoto, cmdIniciarServico)
	if _, err := j.ListarJogadores(context.Background()); !errors.Is(err, ErrJogoParado) {
		t.Fatalf("com o jogo carregando: erro = %v, queria ErrJogoParado", err)
	}

	time.Sleep(2 * demoraCurta)
	nomes, err := j.ListarJogadores(context.Background())
	if err != nil {
		t.Fatalf("com o jogo ativo: %v", err)
	}
	if strings.Join(nomes, ",") != "Diogo,Pedro" {
		t.Errorf("nomes = %v, queria [Diogo Pedro]", nomes)
	}

	// Mexer na lista devolvida não pode mudar a próxima resposta.
	nomes[0] = "alterado"
	if outra, _ := j.ListarJogadores(context.Background()); outra[0] != "Diogo" {
		t.Errorf("a lista interna foi alterada por fora: %v", outra)
	}
}

func TestFonteLogDemo(t *testing.T) {
	agora := time.Date(2026, 10, 13, 15, 0, 0, 0, time.UTC)
	f := &FonteLog{agora: func() time.Time { return agora }}

	texto, validoAte, err := f.LerLog(context.Background())
	if err != nil {
		t.Fatalf("LerLog: %v", err)
	}
	if !validoAte.Equal(agora) {
		t.Errorf("validoAte = %v, queria %v", validoAte, agora)
	}

	linhas := strings.Split(strings.TrimSpace(texto), "\n")
	if len(linhas) != 2*len(sessoesDemo) {
		t.Fatalf("linhas = %d, queria %d", len(linhas), 2*len(sessoesDemo))
	}
	// Linha literal: a primeira entrada do Diogo, três dias antes de "agora".
	quer := `[10-10-26 20:00:00.000] 76561198000000001 "Diogo" fully connected (10000,10000,0).`
	if linhas[0] != quer {
		t.Errorf("primeira linha =\n%s\nqueria\n%s", linhas[0], quer)
	}
}

func TestFonteLogRespeitaOContext(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()

	if _, _, err := NewFonteLog().LerLog(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, queria context.Canceled", err)
	}
}

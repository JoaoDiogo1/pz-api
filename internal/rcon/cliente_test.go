package rcon

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	gorcon "github.com/gorcon/rcon"
	"github.com/gorcon/rcon/rcontest"
)

const senhaDeTeste = "senha-de-teste"

// novoServidor sobe um servidor RCON de mentira (na porta de um loopback livre)
// que responde "resposta" ao comando players.
func novoServidor(t *testing.T, resposta string) *rcontest.Server {
	t.Helper()
	s := rcontest.NewServer(
		rcontest.SetSettings(rcontest.Settings{Password: senhaDeTeste}),
		rcontest.SetCommandHandler(func(c *rcontest.Context) {
			corpo := "Unknown command"
			if c.Request().Body() == "players" {
				corpo = resposta
			}
			_, _ = gorcon.NewPacket(gorcon.SERVERDATA_RESPONSE_VALUE, c.Request().ID, corpo).WriteTo(c.Conn())
		}),
	)
	t.Cleanup(s.Close)
	return s
}

// novoServidorTravado aceita o comando mas nunca responde, até o teste liberar.
func novoServidorTravado(t *testing.T) *rcontest.Server {
	t.Helper()
	liberar := make(chan struct{})
	s := rcontest.NewServer(
		rcontest.SetSettings(rcontest.Settings{Password: senhaDeTeste}),
		rcontest.SetCommandHandler(func(c *rcontest.Context) { <-liberar }),
	)
	t.Cleanup(s.Close)                   // roda por último...
	t.Cleanup(func() { close(liberar) }) // ...porque este roda primeiro e destrava o handler
	return s
}

func TestListarJogadores(t *testing.T) {
	s := novoServidor(t, "Players connected (2):\n-Diogo\n-Amigo\n")
	c := NewCliente(s.Addr(), senhaDeTeste)

	got, err := c.ListarJogadores(t.Context())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if want := []string{"Diogo", "Amigo"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestListarJogadoresSenhaErrada(t *testing.T) {
	s := novoServidor(t, "Players connected (0):\n")
	c := NewCliente(s.Addr(), "senha-errada")

	_, err := c.ListarJogadores(t.Context())
	if !errors.Is(err, gorcon.ErrAuthFailed) {
		t.Fatalf("err = %v, want gorcon.ErrAuthFailed", err)
	}
}

func TestListarJogadoresSaidaInesperada(t *testing.T) {
	s := novoServidor(t, "Unknown command players")
	c := NewCliente(s.Addr(), senhaDeTeste)

	_, err := c.ListarJogadores(t.Context())
	if !errors.Is(err, ErrSaidaInesperada) {
		t.Fatalf("err = %v, want ErrSaidaInesperada", err)
	}
}

func TestListarJogadoresServidorFora(t *testing.T) {
	s := novoServidor(t, "")
	endereco := s.Addr()
	s.Close() // agora ninguém escuta nessa porta

	c := NewCliente(endereco, senhaDeTeste)
	if _, err := c.ListarJogadores(t.Context()); err == nil {
		t.Fatal("err = nil, want erro de conexão recusada")
	}
}

func TestListarJogadoresRespeitaCancelamento(t *testing.T) {
	s := novoServidorTravado(t)
	c := NewCliente(s.Addr(), senhaDeTeste)

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(50*time.Millisecond, cancel)

	inicio := time.Now()
	_, err := c.ListarJogadores(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(inicio); d > 2*time.Second {
		t.Errorf("demorou %v para perceber o cancelamento", d)
	}
}

func TestListarJogadoresRespeitaPrazo(t *testing.T) {
	s := novoServidorTravado(t)
	c := NewCliente(s.Addr(), senhaDeTeste)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	inicio := time.Now()
	_, err := c.ListarJogadores(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(inicio); d > 2*time.Second {
		t.Errorf("demorou %v para respeitar o prazo", d)
	}
}

func TestClienteNaoVazaSenhaNoFormato(t *testing.T) {
	c := NewCliente("127.0.0.1:27015", "SEGREDO-123")

	for _, formato := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(formato, c); strings.Contains(got, "SEGREDO-123") {
			t.Errorf("formato %s vazou a senha: %s", formato, got)
		}
	}
}

package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

// remotoRoteiro responde aos comandos pelo conteúdo e conta as chamadas.
// Protegido por mutex: o job de desligar pode chamá-lo em outra goroutine.
type remotoRoteiro struct {
	mu       sync.Mutex
	servico  string // resposta do systemctl is-active
	iniciou  string // contagem de SERVER STARTED
	luaNet   string // contagem de LuaNet: Initialization [DONE]
	erro     error
	chamadas int
}

func (r *remotoRoteiro) Executar(ctx context.Context, comando string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chamadas++
	if r.erro != nil {
		return "", r.erro
	}
	switch {
	case strings.Contains(comando, "systemctl is-active"):
		return r.servico + "\n", nil
	case strings.Contains(comando, "SERVER STARTED"):
		return r.iniciou + "\n", nil
	case strings.Contains(comando, "LuaNet: Initialization [DONE]"):
		return r.luaNet + "\n", nil
	}
	return "", nil
}

func (r *remotoRoteiro) mudar(servico, iniciou, luaNet string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.servico, r.iniciou, r.luaNet = servico, iniciou, luaNet
}

func (r *remotoRoteiro) totalChamadas() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.chamadas
}

// relogio é um relógio manual para testar a validade do "pronto" guardado.
type relogio struct{ agora time.Time }

func (c *relogio) ler() time.Time          { return c.agora }
func (c *relogio) avancar(d time.Duration) { c.agora = c.agora.Add(d) }

func novoServidorComRelogio(cliente *clienteFalso, remoto ExecutorRemoto) (*Servidor, *relogio) {
	s := NewServidor(cliente, remoto, jobs.NewRegistro())
	c := &relogio{agora: time.Date(2026, 10, 13, 20, 0, 0, 0, time.UTC)}
	s.agora = c.ler
	return s, c
}

func status(t *testing.T, s *Servidor) Estado {
	t.Helper()
	e, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return e
}

func TestStatusProntoQuandoOJogoCarregou(t *testing.T) {
	remoto := &remotoRoteiro{servico: "active", iniciou: "1", luaNet: "1"}
	s, _ := novoServidorComRelogio(&clienteFalso{estado: "running"}, remoto)

	if e := status(t, s); e != EstadoPronto {
		t.Errorf("estado = %q, queria %q", e, EstadoPronto)
	}
}

func TestStatusCarregandoSemAsDuasProvas(t *testing.T) {
	casos := []struct {
		nome                     string
		servico, iniciou, luaNet string
	}{
		{"serviço subindo", "activating", "0", "0"},
		{"só SERVER STARTED", "active", "1", "0"},
		{"só LuaNet", "active", "0", "1"},
		{"serviço parado", "inactive", "1", "1"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			remoto := &remotoRoteiro{servico: c.servico, iniciou: c.iniciou, luaNet: c.luaNet}
			s, _ := novoServidorComRelogio(&clienteFalso{estado: "running"}, remoto)

			if e := status(t, s); e != EstadoCarregando {
				t.Errorf("estado = %q, queria %q", e, EstadoCarregando)
			}
		})
	}
}

func TestStatusErroNoRemotoContaComoCarregando(t *testing.T) {
	remoto := &remotoRoteiro{erro: errors.New("agente SSM indisponível")}
	s, _ := novoServidorComRelogio(&clienteFalso{estado: "running"}, remoto)

	if e := status(t, s); e != EstadoCarregando {
		t.Errorf("estado = %q, queria %q", e, EstadoCarregando)
	}
}

func TestStatusGuardaOProntoPorUmTempo(t *testing.T) {
	remoto := &remotoRoteiro{servico: "active", iniciou: "1", luaNet: "1"}
	s, relogio := novoServidorComRelogio(&clienteFalso{estado: "running"}, remoto)

	if e := status(t, s); e != EstadoPronto {
		t.Fatalf("primeira consulta = %q, queria %q", e, EstadoPronto)
	}
	depoisDaPrimeira := remoto.totalChamadas()

	// O jogo cai, mas dentro da validade o Status confia no que guardou
	// e não manda comando nenhum.
	remoto.mudar("inactive", "0", "0")
	relogio.avancar(validadeJogoPronto - time.Second)
	if e := status(t, s); e != EstadoPronto {
		t.Errorf("dentro da validade = %q, queria %q", e, EstadoPronto)
	}
	if remoto.totalChamadas() != depoisDaPrimeira {
		t.Errorf("chamadas ao remoto = %d, queria %d (sem perguntar de novo)", remoto.totalChamadas(), depoisDaPrimeira)
	}

	// Passada a validade, pergunta de novo e vê que não está mais pronto.
	relogio.avancar(2 * time.Second)
	if e := status(t, s); e != EstadoCarregando {
		t.Errorf("depois da validade = %q, queria %q", e, EstadoCarregando)
	}
}

func TestStatusEsqueceOProntoQuandoAMaquinaDesliga(t *testing.T) {
	cliente := &clienteFalso{estado: "running"}
	remoto := &remotoRoteiro{servico: "active", iniciou: "1", luaNet: "1"}
	s, _ := novoServidorComRelogio(cliente, remoto)

	if e := status(t, s); e != EstadoPronto {
		t.Fatalf("primeira consulta = %q, queria %q", e, EstadoPronto)
	}

	cliente.estado = "stopped"
	if e := status(t, s); e != EstadoDesligado {
		t.Fatalf("com a máquina parada = %q, queria %q", e, EstadoDesligado)
	}

	// Religou, mas o jogo ainda está subindo: não pode reaproveitar o "pronto" antigo.
	cliente.estado = "running"
	remoto.mudar("activating", "0", "0")
	if e := status(t, s); e != EstadoCarregando {
		t.Errorf("depois de religar = %q, queria %q", e, EstadoCarregando)
	}
}

func TestIniciarDesligarEsqueceOPronto(t *testing.T) {
	remoto := &remotoRoteiro{servico: "active", iniciou: "1", luaNet: "1"}
	s, _ := novoServidorComRelogio(&clienteFalso{estado: "running"}, remoto)

	if e := status(t, s); e != EstadoPronto {
		t.Fatalf("primeira consulta = %q, queria %q", e, EstadoPronto)
	}

	remoto.mudar("deactivating", "1", "1")
	if _, err := s.IniciarDesligar(); err != nil {
		t.Fatalf("IniciarDesligar: %v", err)
	}
	if e := status(t, s); e != EstadoCarregando {
		t.Errorf("depois de pedir para desligar = %q, queria %q", e, EstadoCarregando)
	}
}

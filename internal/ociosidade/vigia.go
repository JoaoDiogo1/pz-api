// Package ociosidade desliga o servidor do jogo sozinho quando ele fica pronto
// e vazio por tempo demais. O desligamento é o mesmo do botão Desligar: para o
// jogo, espera o backup confirmado no log e só então desliga a máquina.
package ociosidade

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/presenca"
	"github.com/JoaoDiogo1/pz-api/internal/server"
)

// fotoVelha: uma foto da presença mais antiga que isso não serve para decidir
// nada (o coletor consulta a cada 15 s; 2 min sem foto nova é falha).
const fotoVelha = 2 * time.Minute

// LeitorPresenca é o que o vigia precisa da presença de jogadores.
type LeitorPresenca interface {
	Atual() presenca.Foto
}

// Desligador é o que o vigia precisa do Servidor.
type Desligador interface {
	Status(ctx context.Context) (server.Estado, error)
	IniciarDesligar() (jobs.Job, error)
}

// Vigia conta há quanto tempo o jogo está pronto e sem ninguém.
//
// Regra de ouro: na dúvida, NÃO desliga. Qualquer incerteza (erro ao consultar
// o estado, presença indisponível ou foto velha) zera a contagem.
type Vigia struct {
	presenca LeitorPresenca
	servidor Desligador
	limite   time.Duration
	agora    func() time.Time

	mu         sync.Mutex
	vazioDesde time.Time // zero = não está contando

	anotador interface {
		Registrar(quem, tipo, detalhe string)
	} // opcional: o histórico
}

// AnotarEventosEm liga o histórico: cada desligamento por ociosidade é anotado.
func (v *Vigia) AnotarEventosEm(a interface {
	Registrar(quem, tipo, detalhe string)
}) {
	v.anotador = a
}

// New cria o vigia. limite é quanto tempo pronto e vazio até desligar.
func New(p LeitorPresenca, s Desligador, limite time.Duration) *Vigia {
	return &Vigia{presenca: p, servidor: s, limite: limite, agora: time.Now}
}

// Verificar olha o servidor uma vez e devolve true se mandou desligar.
func (v *Vigia) Verificar(ctx context.Context) bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.prontoEVazio(ctx) {
		v.vazioDesde = time.Time{}
		return false
	}

	agora := v.agora()
	if v.vazioDesde.IsZero() {
		v.vazioDesde = agora
		return false
	}
	if agora.Sub(v.vazioDesde) < v.limite {
		return false
	}

	job, err := v.servidor.IniciarDesligar()
	if err != nil {
		log.Printf("ociosidade: servidor vazio há %s, mas não deu para desligar: %v", v.limite, err)
		return false
	}
	log.Printf("ociosidade: servidor pronto e vazio há %s, desligando com backup (job %s)", v.limite, job.ID)
	if v.anotador != nil {
		v.anotador.Registrar("vigia", "desligar", "servidor pronto e vazio há "+v.limite.String())
	}
	v.vazioDesde = time.Time{}
	return true
}

// prontoEVazio só diz true quando há certeza: jogo pronto e foto recente,
// disponível e sem nenhum jogador.
func (v *Vigia) prontoEVazio(ctx context.Context) bool {
	estado, err := v.servidor.Status(ctx)
	if err != nil || estado != server.EstadoPronto {
		return false
	}

	foto := v.presenca.Atual()
	if !foto.Disponivel || v.agora().Sub(foto.AtualizadoEm) > fotoVelha {
		return false
	}
	return len(foto.Jogadores) == 0
}

// Rodar verifica a cada intervalo até o context ser cancelado.
func (v *Vigia) Rodar(ctx context.Context, intervalo time.Duration) {
	t := time.NewTicker(intervalo)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			v.Verificar(ctx)
		}
	}
}

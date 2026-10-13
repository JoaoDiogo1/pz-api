// Package presenca mantém uma "foto" de quem está online no servidor de jogo.
package presenca

import (
	"context"
	"slices"
	"sync"
	"time"
)

// ConsultorJogadores é tudo o que o coletor precisa de quem fala com o jogo.
// Quem implementa (o adaptador RCON) fica de fora: o coletor só conhece esta
// interface, então nos testes entra um fake no lugar.
type ConsultorJogadores interface {
	ListarJogadores(ctx context.Context) ([]string, error)
}

// Foto é o resultado da última consulta ao servidor.
type Foto struct {
	Jogadores []string `json:"jogadores"`
	// AtualizadoEm é quando a última consulta terminou, com sucesso ou não.
	AtualizadoEm time.Time `json:"atualizado_em"`
	// Disponivel é false quando a última consulta falhou ou ainda não rodou.
	// Nesse caso a lista de jogadores não é confiável (e vem vazia).
	Disponivel bool `json:"disponivel"`
}

const (
	// tempoMaximoConsulta evita que uma consulta presa segure o coletor para sempre.
	tempoMaximoConsulta = 5 * time.Second
	// intervaloPadrao é usado quando Rodar recebe um intervalo inválido.
	intervaloPadrao = 15 * time.Second
)

// Coletor guarda a foto mais recente e sabe atualizá-la.
type Coletor struct {
	consultor ConsultorJogadores
	agora     func() time.Time // trocável nos testes

	mu   sync.RWMutex
	foto Foto
}

// NewColetor cria um coletor. Antes da primeira consulta, a foto é "indisponível".
func NewColetor(consultor ConsultorJogadores) *Coletor {
	return &Coletor{
		consultor: consultor,
		agora:     time.Now,
		foto:      Foto{Jogadores: []string{}},
	}
}

// Atual devolve uma cópia da foto mais recente. A cópia da lista evita que
// quem chama altere, sem querer, o que o coletor guarda.
func (c *Coletor) Atual() Foto {
	c.mu.RLock()
	defer c.mu.RUnlock()

	f := c.foto
	f.Jogadores = slices.Clone(c.foto.Jogadores)
	return f
}

// Rodar consulta o servidor logo ao começar e depois a cada intervalo, até o
// contexto ser cancelado. Rodar BLOQUEIA: quem chama decide se quer uma
// goroutine, por exemplo "go coletor.Rodar(ctx, 15*time.Second)".
func (c *Coletor) Rodar(ctx context.Context, intervalo time.Duration) {
	if intervalo <= 0 {
		intervalo = intervaloPadrao // time.NewTicker entra em pânico com intervalo <= 0
	}

	c.atualizar(ctx)

	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.atualizar(ctx)
		}
	}
}

// atualizar faz uma consulta e troca a foto. Fica separado do laço de repetição
// para poder ser testado sem relógio e sem goroutine.
func (c *Coletor) atualizar(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, tempoMaximoConsulta)
	defer cancel()

	jogadores, err := c.consultor.ListarJogadores(ctx)

	nova := Foto{Jogadores: []string{}, AtualizadoEm: c.agora()}
	if err == nil {
		nova.Jogadores = append(nova.Jogadores, jogadores...)
		nova.Disponivel = true
	}

	c.mu.Lock()
	c.foto = nova
	c.mu.Unlock()
}

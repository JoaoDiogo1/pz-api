// Package eventos guarda o histórico do servidor: quem ligou, quem desligou,
// quando o jogo ficou pronto, quando o backup foi confirmado e o que falhou.
// É o "livro de ocorrências" da portaria: cada um anota o que fez, e o admin
// lê depois.
package eventos

import (
	"context"
	"log"
	"time"
)

// Tipos de evento (o painel escolhe o ícone e a cor por eles).
const (
	TipoLigar        = "ligar"
	TipoDesligar     = "desligar"
	TipoPronto       = "pronto"
	TipoBackup       = "backup"
	TipoFalha        = "falha"
	TipoTemporada    = "temporada"
	TipoHonra        = "honra" // versão antiga (antes das condecorações); fica para o histórico
	TipoCondecoracao = "condecoracao"
	TipoVisual       = "visual"
	TipoAPI          = "api"
)

// Evento é uma linha do histórico.
type Evento struct {
	ID      int64     `json:"id"`
	Quando  time.Time `json:"quando"`
	Quem    string    `json:"quem"`
	Tipo    string    `json:"tipo"`
	Detalhe string    `json:"detalhe"`
}

// Banco é onde os eventos ficam (o SQLite da API).
type Banco interface {
	InserirEvento(ctx context.Context, e Evento) error
	ListarEventos(ctx context.Context, limite int) ([]Evento, error)
}

// Registro anota e lista eventos. Anotar nunca trava nem derruba quem anota:
// se o banco falhar, o erro só vai para o log.
type Registro struct {
	banco Banco
	agora func() time.Time
}

// New cria o registro sobre o banco.
func New(b Banco) *Registro { return &Registro{banco: b, agora: time.Now} }

// Registrar anota um evento agora. Um Registro nil não faz nada, para quem
// anota não precisar conferir se o histórico está ligado.
func (r *Registro) Registrar(quem, tipo, detalhe string) {
	if r == nil {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	e := Evento{Quando: r.agora().UTC(), Quem: quem, Tipo: tipo, Detalhe: detalhe}
	if err := r.banco.InserirEvento(ctx, e); err != nil {
		log.Printf("eventos: não deu para anotar %q de %s: %v", tipo, quem, err)
	}
}

// Listar devolve os eventos mais recentes primeiro.
func (r *Registro) Listar(ctx context.Context, limite int) ([]Evento, error) {
	return r.banco.ListarEventos(ctx, limite)
}

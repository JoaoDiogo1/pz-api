package estatisticas

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// FonteLog entrega o texto do log de usuários do jogo e até quando ele vale.
// validoAte é o limite para sessões ainda abertas: quem lê o log com o servidor
// ligado devolve "agora"; uma fonte que guarda o log depois que o servidor
// desliga deve devolver o último momento em que o servidor estava no ar.
// A implementação real (SSM ou CloudWatch) fica num adaptador.
type FonteLog interface {
	LerLog(ctx context.Context) (texto string, validoAte time.Time, err error)
}

// Relatorio é o que o serviço guarda e a rota devolve.
type Relatorio struct {
	Estatisticas
	EventosLidos      int  `json:"eventos_lidos"`
	LinhasDescartadas int  `json:"linhas_descartadas"`
	Atualizado        bool `json:"atualizado"`
}

const (
	intervaloPadrao = 5 * time.Minute
	prazoLeitura    = 30 * time.Second
)

// Servico lê o log, calcula as estatísticas e guarda o último resultado.
type Servico struct {
	fonte FonteLog
	fuso  *time.Location

	mu       sync.RWMutex
	atual    Relatorio
	temDados bool
}

// NewServico cria o serviço. fuso é o fuso horário em que o log foi escrito.
func NewServico(fonte FonteLog, fuso *time.Location) *Servico {
	return &Servico{fonte: fonte, fuso: fuso}
}

// Atualizar lê o log uma vez e recalcula. Se a leitura falhar, o último
// resultado continua guardado, marcado como não atualizado.
func (s *Servico) Atualizar(ctx context.Context) error {
	texto, validoAte, err := s.fonte.LerLog(ctx)
	if err != nil {
		s.mu.Lock()
		s.atual.Atualizado = false
		s.mu.Unlock()
		return fmt.Errorf("ler log de usuários: %w", err)
	}

	eventos, descartadas, err := ParsearLog(strings.NewReader(texto), s.fuso)
	if err != nil {
		s.mu.Lock()
		s.atual.Atualizado = false
		s.mu.Unlock()
		return err
	}

	novo := Relatorio{
		Estatisticas:      Agregar(eventos, validoAte),
		EventosLidos:      len(eventos),
		LinhasDescartadas: descartadas,
		Atualizado:        true,
	}

	s.mu.Lock()
	s.atual = novo
	s.temDados = true
	s.mu.Unlock()
	return nil
}

// Atual devolve uma cópia do último relatório. ok é false enquanto nenhuma
// leitura deu certo.
func (s *Servico) Atual() (relatorio Relatorio, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	copia := s.atual
	copia.Jogadores = append([]ResumoJogador{}, s.atual.Jogadores...)
	return copia, s.temDados
}

// Rodar atualiza uma vez e depois a cada intervalo, até ctx acabar.
// intervalo <= 0 usa 5 minutos. Cada leitura tem prazo de 30 segundos.
func (s *Servico) Rodar(ctx context.Context, intervalo time.Duration) {
	if intervalo <= 0 {
		intervalo = intervaloPadrao
	}
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	for {
		ctxLeitura, cancelar := context.WithTimeout(ctx, prazoLeitura)
		if err := s.Atualizar(ctxLeitura); err != nil {
			log.Printf("estatísticas: %v", err)
		}
		cancelar()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

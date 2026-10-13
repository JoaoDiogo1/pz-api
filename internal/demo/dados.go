package demo

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrJogoParado imita o RCON sem resposta quando o jogo não está rodando.
var ErrJogoParado = errors.New("modo demonstração: servidor do jogo não está rodando")

// Jogadores finge a consulta de quem está online pelo RCON (implementa
// presenca.ConsultorJogadores). Só responde com o jogo fingido ativo.
type Jogadores struct {
	remoto *Remoto
	nomes  []string
}

// NewJogadores cria a presença fingida com os nomes que aparecerão online.
func NewJogadores(remoto *Remoto, nomes ...string) *Jogadores {
	return &Jogadores{remoto: remoto, nomes: nomes}
}

// ListarJogadores devolve uma cópia dos nomes, ou erro com o jogo parado.
func (j *Jogadores) ListarJogadores(ctx context.Context) ([]string, error) {
	if !j.remoto.JogoAtivo() {
		return nil, ErrJogoParado
	}
	return append([]string{}, j.nomes...), nil
}

// AJUSTAR (junto com o parser em internal/estatisticas): formato do log de
// usuários conhecido do Build 41. O teste deste pacote passa o log fingido
// pelo parser real, para os dois não se separarem.
const layoutLogDemo = "02-01-06 15:04:05.000"

type sessaoDemo struct {
	jogador   string
	steamID   string
	diasAtras int
	inicio    time.Duration // hora do dia, em UTC
	duracao   time.Duration
}

var sessoesDemo = []sessaoDemo{
	{"Diogo", "76561198000000001", 3, 20 * time.Hour, 3 * time.Hour},
	{"Pedro", "76561198000000002", 3, 20*time.Hour + 30*time.Minute, 2 * time.Hour},
	{"Corvo Negro", "76561198000000003", 2, 21 * time.Hour, 90 * time.Minute},
	{"Diogo", "76561198000000001", 2, 19 * time.Hour, 2*time.Hour + 15*time.Minute},
	{"Pedro", "76561198000000002", 1, 22 * time.Hour, 45 * time.Minute},
	{"Ana", "76561198000000004", 1, 22*time.Hour + 10*time.Minute, time.Hour},
}

// FonteLog finge o log de usuários do jogo (implementa estatisticas.FonteLog):
// algumas sessões já encerradas nos últimos dias, contadas a partir de agora.
type FonteLog struct {
	agora func() time.Time
}

// NewFonteLog cria a fonte de log fingida.
func NewFonteLog() *FonteLog {
	return &FonteLog{agora: time.Now}
}

// LerLog monta o texto do log, em UTC, e diz que ele vale até agora.
func (f *FonteLog) LerLog(ctx context.Context) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}

	agora := f.agora()
	hoje := agora.UTC().Truncate(24 * time.Hour)

	type linha struct {
		momento time.Time
		texto   string
	}
	var linhas []linha
	for _, s := range sessoesDemo {
		entrada := hoje.AddDate(0, 0, -s.diasAtras).Add(s.inicio)
		saida := entrada.Add(s.duracao)
		linhas = append(linhas,
			linha{entrada, fmt.Sprintf(`[%s] %s "%s" fully connected (10000,10000,0).`, entrada.Format(layoutLogDemo), s.steamID, s.jogador)},
			linha{saida, fmt.Sprintf(`[%s] %s "%s" disconnected player (10050,10020,0).`, saida.Format(layoutLogDemo), s.steamID, s.jogador)},
		)
	}
	sort.Slice(linhas, func(i, j int) bool { return linhas[i].momento.Before(linhas[j].momento) })

	var texto strings.Builder
	for _, l := range linhas {
		texto.WriteString(l.texto)
		texto.WriteByte('\n')
	}
	return texto.String(), agora, nil
}

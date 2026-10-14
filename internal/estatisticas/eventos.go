package estatisticas

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

// TipoEvento diz se o jogador entrou ou saiu do servidor.
type TipoEvento string

const (
	Entrada TipoEvento = "entrada"
	Saida   TipoEvento = "saida"
)

// Evento é uma entrada ou saída de jogador lida do log do jogo.
type Evento struct {
	Tipo    TipoEvento
	Jogador string
	Momento time.Time
}

// Formato do arquivo *_user.txt, conferido no servidor real (Build 42, 14/10/2026).
// Exemplo: [12-07-26 00:01:05.446] 7656...(owner=7656...) "nome" fully connected (8146,11753,0).
// O momento é dia-mês-ano em UTC; o "(owner=...)" aparece em algumas contas.
const (
	layoutMomento   = "02-01-06 15:04:05.000"
	marcadorEntrada = "fully connected"
	marcadorSaida   = "disconnected player"
)

// linhaUsuario separa: [momento] steamID(owner=steamID, opcional) "nome" resto-da-linha
var linhaUsuario = regexp.MustCompile(`^\[([^\]]+)\]\s+\d+(?:\(owner=\d+\))?\s+"([^"]+)"\s+(.*)$`)

// ParsearLinha transforma uma linha do log em Evento.
// ok=false e err=nil: a linha não é de entrada nem de saída (é ignorada).
// err != nil: a linha parece de entrada/saída, mas o momento não pôde ser lido.
func ParsearLinha(linha string, fuso *time.Location) (evento Evento, ok bool, err error) {
	partes := linhaUsuario.FindStringSubmatch(linha)
	if partes == nil {
		return Evento{}, false, nil
	}
	momentoTexto, jogador, resto := partes[1], partes[2], partes[3]

	var tipo TipoEvento
	switch {
	case strings.HasPrefix(resto, marcadorEntrada):
		tipo = Entrada
	case strings.HasPrefix(resto, marcadorSaida):
		tipo = Saida
	default:
		return Evento{}, false, nil
	}

	momento, err := time.ParseInLocation(layoutMomento, momentoTexto, fuso)
	if err != nil {
		return Evento{}, false, fmt.Errorf("momento inválido %q: %w", momentoTexto, err)
	}

	return Evento{Tipo: tipo, Jogador: jogador, Momento: momento}, true, nil
}

// ParsearLog lê o log inteiro e devolve os eventos na ordem em que aparecem.
// Linhas reconhecidas mas com momento inválido são contadas em descartadas,
// para que uma linha estranha não derrube a estatística toda.
func ParsearLog(r io.Reader, fuso *time.Location) (eventos []Evento, descartadas int, err error) {
	leitor := bufio.NewScanner(r)
	for leitor.Scan() {
		evento, ok, errLinha := ParsearLinha(leitor.Text(), fuso)
		if errLinha != nil {
			descartadas++
			continue
		}
		if ok {
			eventos = append(eventos, evento)
		}
	}
	if err := leitor.Err(); err != nil {
		return nil, 0, fmt.Errorf("ler log: %w", err)
	}
	return eventos, descartadas, nil
}

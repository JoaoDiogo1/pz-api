// Package logjogo lê o log do console do jogo (server-console.txt) aos
// pedaços, para o painel mostrar "ao vivo": o navegador pergunta "o que tem de
// novo depois da posição N?" a cada poucos segundos. É o tail -f feito em
// prestações, sem conexão aberta e sem rodar comando nenhum.
package logjogo

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/JoaoDiogo1/pz-api/internal/diagnostico"
)

const (
	// Na primeira leitura (desde < 0), mostra só o final do arquivo.
	tamanhoInicial = 16 << 10
	// Por pedido, no máximo isto de texto novo.
	tamanhoMaximo = 64 << 10
)

// Trecho é o que o painel recebe.
type Trecho struct {
	Linhas     []string `json:"linhas"`
	Proximo    int64    `json:"proximo"`    // a posição para o próximo pedido
	Reiniciado bool     `json:"reiniciado"` // o arquivo encolheu (o jogo reiniciou e começou um log novo)
}

// Leitor lê um arquivo de log.
type Leitor struct{ caminho string }

// New lê o arquivo do caminho dado.
func New(caminho string) *Leitor { return &Leitor{caminho: caminho} }

// Caminho é o arquivo lido.
func (l *Leitor) Caminho() string { return l.caminho }

// Ler devolve as linhas completas a partir da posição desde. Com desde < 0,
// começa perto do fim. Uma linha ainda sendo escrita (sem \n) fica para o
// próximo pedido. As linhas saem mascaradas (IPs de jogadores e IDs da AWS).
func (l *Leitor) Ler(desde int64) (Trecho, error) {
	f, err := os.Open(l.caminho)
	if err != nil {
		return Trecho{}, fmt.Errorf("abrir o log do jogo: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return Trecho{}, fmt.Errorf("consultar o log do jogo: %w", err)
	}
	tamanho := info.Size()

	t := Trecho{Linhas: []string{}}
	inicio := desde
	pularParcial := false
	switch {
	case desde < 0:
		inicio = max(0, tamanho-tamanhoInicial)
		pularParcial = inicio > 0 // começou no meio de uma linha
	case desde > tamanho:
		inicio, t.Reiniciado = 0, true
	}
	fim := min(tamanho, inicio+tamanhoMaximo)
	if fim <= inicio {
		t.Proximo = inicio
		return t, nil
	}

	pedaco := make([]byte, fim-inicio)
	if _, err := f.ReadAt(pedaco, inicio); err != nil && err != io.EOF {
		return Trecho{}, fmt.Errorf("ler o log do jogo: %w", err)
	}

	ultimaQuebra := bytes.LastIndexByte(pedaco, '\n')
	if ultimaQuebra < 0 {
		t.Proximo = inicio // nenhuma linha completa ainda
		return t, nil
	}
	completo := pedaco[:ultimaQuebra]
	t.Proximo = inicio + int64(ultimaQuebra) + 1

	if pularParcial {
		if i := bytes.IndexByte(completo, '\n'); i >= 0 {
			completo = completo[i+1:]
		} else {
			completo = nil
		}
	}
	if len(completo) == 0 {
		return t, nil
	}
	for _, linha := range bytes.Split(completo, []byte("\n")) {
		t.Linhas = append(t.Linhas, diagnostico.Mascarar(string(bytes.TrimRight(linha, "\r"))))
	}
	return t, nil
}

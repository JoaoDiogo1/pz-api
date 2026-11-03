// Package ponte lê os arquivos gravados pelo mod PZ API Ponte (pasta mod/
// deste repositório) dentro de Zomboid/Lua do servidor:
//
//	pzapi_eventos.log : uma linha JSON por acontecimento (mortes, curativos...)
//	pzapi_fotos.json  : a ficha mais recente de cada jogador
//
// Só lê; quem grava é o jogo.
package ponte

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ranking"
)

const (
	ArquivoEventos = "pzapi_eventos.log"
	ArquivoFotos   = "pzapi_fotos.json"
	// maxLinha: uma linha de evento é pequena; mais que isso é lixo.
	maxLinha = 64 * 1024
)

// Dados é o que o mod gravou até agora.
type Dados struct {
	Eventos []ranking.EventoJogo
	Resumos map[string]ranking.FotoResumo // contadores que o ranking usa
	Fichas  map[string]json.RawMessage    // ficha completa, para a aba Personagem
}

// Leitor lê os arquivos e guarda o resultado enquanto eles não mudarem.
type Leitor struct {
	pasta string

	mu    sync.Mutex
	marca string
	dados Dados
}

func NewLeitor(pasta string) *Leitor {
	return &Leitor{pasta: pasta}
}

// Ler devolve os eventos e as fichas. Sem arquivos (o mod ainda não rodou),
// devolve vazio, sem erro.
func (l *Leitor) Ler() (Dados, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	marca, err := l.marcaAtual()
	if err != nil {
		return Dados{}, err
	}
	if marca == l.marca {
		return l.dados, nil
	}
	eventos, err := lerEventos(filepath.Join(l.pasta, ArquivoEventos))
	if err != nil {
		return Dados{}, err
	}
	resumos, fichas, err := lerFotos(filepath.Join(l.pasta, ArquivoFotos))
	if err != nil {
		return Dados{}, err
	}
	l.marca = marca
	l.dados = Dados{Eventos: eventos, Resumos: resumos, Fichas: fichas}
	return l.dados, nil
}

// marcaAtual muda sempre que um dos arquivos muda (tamanho ou data).
func (l *Leitor) marcaAtual() (string, error) {
	var partes []string
	for _, nome := range []string{ArquivoEventos, ArquivoFotos} {
		info, err := os.Stat(filepath.Join(l.pasta, nome))
		if errors.Is(err, fs.ErrNotExist) {
			partes = append(partes, nome+":-")
			continue
		}
		if err != nil {
			return "", fmt.Errorf("ler %s: %w", nome, err)
		}
		partes = append(partes, fmt.Sprintf("%s:%d:%d", nome, info.Size(), info.ModTime().UnixNano()))
	}
	return strings.Join(partes, "|"), nil
}

func lerEventos(caminho string) ([]ranking.EventoJogo, error) {
	f, err := os.Open(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir eventos do mod: %w", err)
	}
	defer f.Close()
	var lista []ranking.EventoJogo
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), maxLinha)
	for sc.Scan() {
		linha := bytes.TrimSpace(sc.Bytes())
		if len(linha) == 0 {
			continue
		}
		var e ranking.EventoJogo
		// Linha estragada (o jogo caiu no meio da gravação): pula.
		if json.Unmarshal(linha, &e) != nil || e.Jogador == "" || e.Tipo == "" || e.T <= 0 {
			continue
		}
		lista = append(lista, e)
	}
	if err := sc.Err(); err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return nil, fmt.Errorf("ler eventos do mod: %w", err)
	}
	return lista, nil
}

func lerFotos(caminho string) (map[string]ranking.FotoResumo, map[string]json.RawMessage, error) {
	conteudo, err := os.ReadFile(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]ranking.FotoResumo{}, map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("ler fotos do mod: %w", err)
	}
	var arquivo struct {
		Jogadores map[string]json.RawMessage `json:"jogadores"`
	}
	// O jogo regrava o arquivo inteiro a cada 30 s: se pegou no meio, fica
	// sem fichas desta vez (na próxima leitura vem certo).
	if json.Unmarshal(conteudo, &arquivo) != nil {
		return map[string]ranking.FotoResumo{}, map[string]json.RawMessage{}, nil
	}
	resumos := map[string]ranking.FotoResumo{}
	fichas := map[string]json.RawMessage{}
	for nome, bruto := range arquivo.Jogadores {
		var f struct {
			RecebidaEm int64 `json:"recebida_em"`
			Contadores struct {
				GuardouBase     int `json:"guardou_base"`
				MetrosComAmigos int `json:"metros_com_amigos"`
			} `json:"contadores"`
		}
		if json.Unmarshal(bruto, &f) != nil {
			continue
		}
		resumos[nome] = ranking.FotoResumo{RecebidaEm: f.RecebidaEm, GuardouBase: f.Contadores.GuardouBase, MetrosComAmigos: f.Contadores.MetrosComAmigos}
		fichas[nome] = bruto
	}
	return resumos, fichas, nil
}

// FichaDe acha a ficha de um jogador sem diferenciar maiúsculas (no painel é
// "Sly", no jogo pode ser "sly") e diz quando ela foi tirada.
func (d Dados) FichaDe(nome string) (json.RawMessage, time.Time, bool) {
	for n, ficha := range d.Fichas {
		if strings.EqualFold(n, nome) {
			return ficha, time.UnixMilli(d.Resumos[n].RecebidaEm).UTC(), true
		}
	}
	return nil, time.Time{}, false
}

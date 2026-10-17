// Package maquina lê a saúde da própria máquina do jogo direto do /proc:
// processador, memória, disco, há quanto tempo está ligada e quanta memória
// o processo do jogo usa. Só leitura, sem comando nenhum: é como olhar o
// painel do carro, não abrir o capô.
package maquina

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Saude é a foto da máquina num instante.
type Saude struct {
	CPUPercent float64       `json:"cpu_percent"`
	Nucleos    int           `json:"nucleos"`
	MemTotal   uint64        `json:"mem_total"` // bytes
	MemUsada   uint64        `json:"mem_usada"`
	SwapTotal  uint64        `json:"swap_total"`
	SwapUsada  uint64        `json:"swap_usada"`
	DiscoTotal uint64        `json:"disco_total"`
	DiscoUsado uint64        `json:"disco_usado"`
	LigadaHa   int64         `json:"ligada_ha_segundos"`
	Jogo       *ProcessoJogo `json:"jogo"` // nil quando o jogo não está rodando
}

// ProcessoJogo é o consumo do servidor do jogo (Java).
type ProcessoJogo struct {
	PID      int    `json:"pid"`
	MemUsada uint64 `json:"mem_usada"` // memória residente (RSS), em bytes
	HeapMax  uint64 `json:"heap_max"`  // o -Xmx da linha de comando; 0 se não achou
}

// Leitor lê os arquivos do /proc. Os caminhos são configuráveis para os
// testes usarem uma pasta falsa.
type Leitor struct {
	raizProc  string
	raizDisco string
	esperaCPU time.Duration
}

// New lê a máquina real (/proc e o disco /).
func New() *Leitor {
	return &Leitor{raizProc: "/proc", raizDisco: "/", esperaCPU: 300 * time.Millisecond}
}

// Ler monta a foto. A CPU é medida em duas leituras com uma pausa curta
// entre elas (o /proc/stat só tem contadores acumulados desde o boot).
func (l *Leitor) Ler() (Saude, error) {
	var s Saude

	antes, err := l.lerCPU()
	if err != nil {
		return s, err
	}
	time.Sleep(l.esperaCPU)
	depois, err := l.lerCPU()
	if err != nil {
		return s, err
	}
	s.CPUPercent = antes.percentualAte(depois)
	s.Nucleos = runtime.NumCPU()

	mem, err := l.lerMeminfo()
	if err != nil {
		return s, err
	}
	s.MemTotal = mem["MemTotal"]
	if disp, ok := mem["MemAvailable"]; ok && disp <= s.MemTotal {
		s.MemUsada = s.MemTotal - disp
	}
	s.SwapTotal = mem["SwapTotal"]
	if livre := mem["SwapFree"]; livre <= s.SwapTotal {
		s.SwapUsada = s.SwapTotal - livre
	}

	s.DiscoTotal, s.DiscoUsado, err = espacoEmDisco(l.raizDisco)
	if err != nil {
		return s, err
	}

	if seg, err := l.lerUptime(); err == nil {
		s.LigadaHa = seg
	}

	s.Jogo = l.acharJogo()
	return s, nil
}

// contadoresCPU são os tempos acumulados da linha "cpu" do /proc/stat.
type contadoresCPU struct{ ocupado, total uint64 }

func (a contadoresCPU) percentualAte(b contadoresCPU) float64 {
	if b.total <= a.total {
		return 0
	}
	p := float64(b.ocupado-a.ocupado) / float64(b.total-a.total) * 100
	return float64(int(p*10+0.5)) / 10 // uma casa decimal
}

func (l *Leitor) lerCPU() (contadoresCPU, error) {
	dados, err := os.ReadFile(filepath.Join(l.raizProc, "stat"))
	if err != nil {
		return contadoresCPU{}, fmt.Errorf("ler /proc/stat: %w", err)
	}
	linha, _, _ := bytes.Cut(dados, []byte("\n"))
	campos := strings.Fields(string(linha))
	if len(campos) < 5 || campos[0] != "cpu" {
		return contadoresCPU{}, fmt.Errorf("formato inesperado do /proc/stat: %q", linha)
	}
	var c contadoresCPU
	for i, campo := range campos[1:] {
		v, err := strconv.ParseUint(campo, 10, 64)
		if err != nil {
			return contadoresCPU{}, fmt.Errorf("número inválido no /proc/stat: %q", campo)
		}
		c.total += v
		// idle (4º) e iowait (5º) contam como parado.
		if i != 3 && i != 4 {
			c.ocupado += v
		}
	}
	return c, nil
}

// lerMeminfo devolve os campos do /proc/meminfo em bytes.
func (l *Leitor) lerMeminfo() (map[string]uint64, error) {
	f, err := os.Open(filepath.Join(l.raizProc, "meminfo"))
	if err != nil {
		return nil, fmt.Errorf("ler /proc/meminfo: %w", err)
	}
	defer f.Close()

	valores := map[string]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		nome, resto, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		campos := strings.Fields(resto)
		if len(campos) == 0 {
			continue
		}
		v, err := strconv.ParseUint(campos[0], 10, 64)
		if err != nil {
			continue
		}
		if len(campos) > 1 && campos[1] == "kB" {
			v *= 1024
		}
		valores[nome] = v
	}
	if _, ok := valores["MemTotal"]; !ok {
		return nil, fmt.Errorf("MemTotal ausente no /proc/meminfo")
	}
	return valores, sc.Err()
}

func (l *Leitor) lerUptime() (int64, error) {
	dados, err := os.ReadFile(filepath.Join(l.raizProc, "uptime"))
	if err != nil {
		return 0, err
	}
	campos := strings.Fields(string(dados))
	if len(campos) == 0 {
		return 0, fmt.Errorf("uptime vazio")
	}
	seg, err := strconv.ParseFloat(campos[0], 64)
	if err != nil {
		return 0, err
	}
	return int64(seg), nil
}

// acharJogo procura o processo do servidor do jogo. O executável do B42 se
// chama ProjectZomboid64 (o nome curto do Linux corta em 15 letras) e a
// linha de comando tem a classe zombie.network.GameServer.
func (l *Leitor) acharJogo() *ProcessoJogo {
	entradas, err := os.ReadDir(l.raizProc)
	if err != nil {
		return nil
	}
	for _, e := range entradas {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || !e.IsDir() {
			continue
		}
		dir := filepath.Join(l.raizProc, e.Name())
		nome, _ := os.ReadFile(filepath.Join(dir, "comm"))
		cmdline, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		if !strings.HasPrefix(strings.TrimSpace(string(nome)), "ProjectZomboid") &&
			!bytes.Contains(cmdline, []byte("zombie.network.GameServer")) {
			continue
		}
		return &ProcessoJogo{PID: pid, MemUsada: lerRSS(dir), HeapMax: heapDaLinhaDeComando(cmdline)}
	}
	return nil
}

func lerRSS(dirProcesso string) uint64 {
	f, err := os.Open(filepath.Join(dirProcesso, "status"))
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if resto, ok := strings.CutPrefix(sc.Text(), "VmRSS:"); ok {
			campos := strings.Fields(resto)
			if len(campos) > 0 {
				v, _ := strconv.ParseUint(campos[0], 10, 64)
				return v * 1024
			}
		}
	}
	return 0
}

// heapDaLinhaDeComando acha o -Xmx (ex.: -Xmx10g, -Xmx8192m) nos argumentos,
// que no /proc/PID/cmdline vêm separados por byte zero. Vale o último.
func heapDaLinhaDeComando(cmdline []byte) uint64 {
	var heap uint64
	for _, arg := range bytes.Split(cmdline, []byte{0}) {
		valor, ok := strings.CutPrefix(string(arg), "-Xmx")
		if !ok || valor == "" {
			continue
		}
		mult := uint64(1)
		switch valor[len(valor)-1] {
		case 'k', 'K':
			mult = 1 << 10
		case 'm', 'M':
			mult = 1 << 20
		case 'g', 'G':
			mult = 1 << 30
		}
		if mult > 1 {
			valor = valor[:len(valor)-1]
		}
		if n, err := strconv.ParseUint(valor, 10, 64); err == nil {
			heap = n * mult
		}
	}
	return heap
}

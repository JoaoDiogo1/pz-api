package maquina

import (
	"os"
	"path/filepath"
	"testing"
)

// procFalso monta uma pasta no formato do /proc com o que o teste precisa.
func procFalso(t *testing.T, stat string) string {
	t.Helper()
	raiz := t.TempDir()
	escrever := func(caminho, conteudo string) {
		t.Helper()
		cheio := filepath.Join(raiz, caminho)
		if err := os.MkdirAll(filepath.Dir(cheio), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cheio, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escrever("stat", stat)
	escrever("meminfo", "MemTotal:       16000000 kB\nMemFree:          500000 kB\nMemAvailable:    4000000 kB\nSwapTotal:       4000000 kB\nSwapFree:        3900000 kB\n")
	escrever("uptime", "4321.55 9000.00\n")
	// um processo qualquer e o do jogo
	escrever("1/comm", "systemd\n")
	escrever("1/cmdline", "/sbin/init\x00")
	escrever("777/comm", "ProjectZomboid6\n")
	escrever("777/cmdline", "./ProjectZomboid64\x00-Xms4g\x00-Xmx10g\x00zombie.network.GameServer\x00")
	escrever("777/status", "Name:\tProjectZomboid6\nVmRSS:\t 8808038 kB\n")
	return raiz
}

func TestLer(t *testing.T) {
	raiz := procFalso(t, "cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 1 2 3 4\n")
	l := &Leitor{raizProc: raiz, raizDisco: t.TempDir()}

	s, err := l.Ler()
	if err != nil {
		t.Fatalf("Ler: %v", err)
	}
	if s.MemTotal != 16000000*1024 || s.MemUsada != 12000000*1024 {
		t.Errorf("memória = %d/%d", s.MemUsada, s.MemTotal)
	}
	if s.SwapUsada != 100000*1024 {
		t.Errorf("swap usada = %d", s.SwapUsada)
	}
	if s.LigadaHa != 4321 {
		t.Errorf("ligada há = %d", s.LigadaHa)
	}
	if s.DiscoTotal == 0 {
		t.Error("disco total zerado (o statfs da pasta temporária deveria responder)")
	}
	if s.Jogo == nil {
		t.Fatal("não achou o processo do jogo")
	}
	if s.Jogo.PID != 777 || s.Jogo.MemUsada != 8808038*1024 || s.Jogo.HeapMax != 10<<30 {
		t.Errorf("jogo = %+v", *s.Jogo)
	}
}

func TestSemJogoRodando(t *testing.T) {
	raiz := procFalso(t, "cpu  1 1 1 1 1 0 0 0 0 0\n")
	if err := os.RemoveAll(filepath.Join(raiz, "777")); err != nil {
		t.Fatal(err)
	}
	s, err := (&Leitor{raizProc: raiz, raizDisco: t.TempDir()}).Ler()
	if err != nil {
		t.Fatalf("Ler: %v", err)
	}
	if s.Jogo != nil {
		t.Errorf("jogo = %+v, esperava nil", *s.Jogo)
	}
}

func TestPercentualCPU(t *testing.T) {
	a := contadoresCPU{ocupado: 100, total: 1000}
	b := contadoresCPU{ocupado: 400, total: 2000}
	if p := a.percentualAte(b); p != 30 {
		t.Errorf("percentual = %v, esperava 30", p)
	}
	if p := b.percentualAte(a); p != 0 {
		t.Errorf("contadores voltando atrás devem dar 0, deu %v", p)
	}
}

func TestLerCPUIgnoraOciosoEEspera(t *testing.T) {
	raiz := procFalso(t, "cpu  10 20 30 400 50 6 7 8 0 0\n")
	c, err := (&Leitor{raizProc: raiz}).lerCPU()
	if err != nil {
		t.Fatal(err)
	}
	if c.total != 531 || c.ocupado != 81 {
		t.Errorf("contadores = %+v, esperava ocupado 81 de 531", c)
	}
}

func TestHeapDaLinhaDeComando(t *testing.T) {
	casos := map[string]uint64{
		"java\x00-Xmx10g\x00":          10 << 30,
		"java\x00-Xmx8192m\x00":        8192 << 20,
		"java\x00-Xmx2g\x00-Xmx3g\x00": 3 << 30,
		"java\x00-Xms4g\x00":           0,
		"java\x00-Xmx\x00":             0,
		"java\x00-Xmx1073741824\x00":   1 << 30,
	}
	for cmd, quer := range casos {
		if got := heapDaLinhaDeComando([]byte(cmd)); got != quer {
			t.Errorf("%q: %d, esperava %d", cmd, got, quer)
		}
	}
}

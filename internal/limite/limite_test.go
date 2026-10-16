package limite

import (
	"net/http/httptest"
	"testing"
	"time"
)

// relogio é um relógio de mentira que o teste avança na mão.
type relogio struct{ t time.Time }

func (r *relogio) agora() time.Time { return r.t }

func novoComRelogio(maximo int, janela time.Duration) (*Limitador, *relogio) {
	r := &relogio{t: time.Date(2026, 10, 16, 20, 0, 0, 0, time.UTC)}
	l := New(maximo, janela)
	l.agora = r.agora
	return l, r
}

func TestBloqueiaDepoisDoMaximo(t *testing.T) {
	l, _ := novoComRelogio(3, 15*time.Minute)
	for i := 0; i < 2; i++ {
		l.Falhou("1.2.3.4")
	}
	if b, _ := l.Bloqueado("1.2.3.4"); b {
		t.Fatal("bloqueou com 2 falhas; o máximo é 3")
	}
	l.Falhou("1.2.3.4")
	b, falta := l.Bloqueado("1.2.3.4")
	if !b {
		t.Fatal("não bloqueou com 3 falhas")
	}
	if falta != 15*time.Minute {
		t.Errorf("falta = %s, esperava 15m", falta)
	}
	if b, _ := l.Bloqueado("5.6.7.8"); b {
		t.Error("bloqueou um IP que nunca errou")
	}
}

func TestLiberaQuandoAJanelaAcaba(t *testing.T) {
	l, r := novoComRelogio(2, 10*time.Minute)
	l.Falhou("1.2.3.4")
	r.t = r.t.Add(4 * time.Minute)
	l.Falhou("1.2.3.4")

	r.t = r.t.Add(5 * time.Minute) // 9 min desde a primeira falha
	b, falta := l.Bloqueado("1.2.3.4")
	if !b || falta != time.Minute {
		t.Fatalf("Bloqueado = %v, %s; esperava true, 1m", b, falta)
	}

	r.t = r.t.Add(time.Minute) // 10 min: janela acabou
	if b, _ := l.Bloqueado("1.2.3.4"); b {
		t.Fatal("continuou bloqueado depois da janela")
	}
	l.Falhou("1.2.3.4") // janela nova: conta do zero
	if b, _ := l.Bloqueado("1.2.3.4"); b {
		t.Fatal("a janela nova não começou do zero")
	}
}

func TestAcertarZeraAContagem(t *testing.T) {
	l, _ := novoComRelogio(2, time.Hour)
	l.Falhou("1.2.3.4")
	l.Acertou("1.2.3.4")
	l.Falhou("1.2.3.4")
	if b, _ := l.Bloqueado("1.2.3.4"); b {
		t.Fatal("o acerto não zerou a contagem")
	}
}

func TestMemoriaNaoCresceSemFim(t *testing.T) {
	l, r := novoComRelogio(5, time.Minute)
	for i := 0; i < maxChaves; i++ {
		l.Falhou(string(rune(i)) + "x")
	}
	r.t = r.t.Add(2 * time.Minute) // todas venceram
	l.Falhou("novo")
	if n := len(l.registros); n != 1 {
		t.Fatalf("registros = %d, esperava só o novo (os vencidos apagados)", n)
	}
}

func TestIPDoCliente(t *testing.T) {
	casos := []struct {
		nome      string
		remote    string
		cabecalho map[string]string
		confiar   bool
		quer      string
	}{
		{"sem confiar usa o RemoteAddr", "10.0.0.1:5555", map[string]string{"X-Forwarded-For": "9.9.9.9"}, false, "10.0.0.1"},
		{"viewer address IPv4", "10.0.0.1:5555", map[string]string{"CloudFront-Viewer-Address": "203.0.113.7:46532"}, true, "203.0.113.7"},
		{"viewer address IPv6", "10.0.0.1:5555", map[string]string{"CloudFront-Viewer-Address": "2001:db8::7:46532"}, true, "2001:db8::7"},
		{"x-forwarded-for usa o ULTIMO", "10.0.0.1:5555", map[string]string{"X-Forwarded-For": "1.1.1.1, 203.0.113.9"}, true, "203.0.113.9"},
		{"x-forwarded-for lixo cai no RemoteAddr", "10.0.0.1:5555", map[string]string{"X-Forwarded-For": "nada"}, true, "10.0.0.1"},
		{"RemoteAddr sem porta (Lambda)", "198.51.100.4", nil, true, "198.51.100.4"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/login", nil)
			r.RemoteAddr = c.remote
			for k, v := range c.cabecalho {
				r.Header.Set(k, v)
			}
			if got := IPDoCliente(r, c.confiar); got != c.quer {
				t.Errorf("IPDoCliente = %q, esperava %q", got, c.quer)
			}
		})
	}
}

func TestChave(t *testing.T) {
	if got := Chave("203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("IPv4: %q", got)
	}
	a := Chave("2001:db8:1:2:aaaa::1")
	b := Chave("2001:db8:1:2:bbbb::9")
	if a != b || a != "2001:db8:1:2::/64" {
		t.Errorf("IPv6 do mesmo /64 deveria dar a mesma chave: %q e %q", a, b)
	}
}

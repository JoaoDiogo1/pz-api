package origem

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const segredo = "0123456789abcdef0123456789abcdef"

func pedir(t *testing.T, segredoConfigurado, remote, cabecalho string) (int, string) {
	t.Helper()
	var visto string
	h := Exigir(segredoConfigurado, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto = r.Header.Get(Cabecalho)
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/saude", nil)
	req.RemoteAddr = remote
	if cabecalho != "" {
		req.Header.Set(Cabecalho, cabecalho)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, visto
}

func TestSemSegredoConfiguradoPassaTudo(t *testing.T) {
	if code, _ := pedir(t, "", "203.0.113.7:1234", ""); code != http.StatusOK {
		t.Fatalf("status %d, esperava 200", code)
	}
}

func TestComSegredo(t *testing.T) {
	casos := []struct {
		nome, remote, cabecalho string
		quer                    int
	}{
		{"sem cabeçalho é recusado", "203.0.113.7:1234", "", http.StatusForbidden},
		{"cabeçalho errado é recusado", "203.0.113.7:1234", "outro-valor", http.StatusForbidden},
		{"segredo pela metade é recusado", "203.0.113.7:1234", segredo[:16], http.StatusForbidden},
		{"segredo certo passa", "203.0.113.7:1234", segredo, http.StatusOK},
		{"a própria máquina passa (IPv4)", "127.0.0.1:5000", "", http.StatusOK},
		{"a própria máquina passa (IPv6)", "[::1]:5000", "", http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if code, _ := pedir(t, segredo, c.remote, c.cabecalho); code != c.quer {
				t.Errorf("status %d, esperava %d", code, c.quer)
			}
		})
	}
}

func TestSegredoNaoSegueAdiante(t *testing.T) {
	if _, visto := pedir(t, segredo, "203.0.113.7:1234", segredo); visto != "" {
		t.Errorf("o handler seguinte ainda viu o segredo: %q", visto)
	}
}

package diagnostico

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type executorFalso struct {
	recebido string
	saida    string
	err      error
}

func (e *executorFalso) Executar(ctx context.Context, comando string) (string, error) {
	e.recebido = comando
	return e.saida, e.err
}

func TestRodarUsaOComandoFixoDaLista(t *testing.T) {
	e := &executorFalso{saida: "Status: active\n"}
	r, err := Rodar(context.Background(), e, "firewall", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if e.recebido != "ufw status numbered" {
		t.Errorf("rodou %q", e.recebido)
	}
	if r.Saida != "Status: active\n" || r.Nome != "Firewall" {
		t.Errorf("resultado = %+v", r)
	}
}

func TestRodarRecusaIdForaDaLista(t *testing.T) {
	e := &executorFalso{}
	for _, id := range []string{"", "rm -rf /", "firewall; reboot", "FIREWALL"} {
		if _, err := Rodar(context.Background(), e, id, time.Now()); !errors.Is(err, ErrComandoDesconhecido) {
			t.Errorf("id %q: err = %v, esperava ErrComandoDesconhecido", id, err)
		}
	}
	if e.recebido != "" {
		t.Errorf("executou %q com id inválido", e.recebido)
	}
}

func TestErroDoComandoVaiNoResultado(t *testing.T) {
	e := &executorFalso{saida: "parcial", err: errors.New("comando terminou com status Failed: ERROR: You need to be root")}
	r, err := Rodar(context.Background(), e, "firewall", time.Now())
	if err != nil {
		t.Fatalf("erro do comando não deveria virar erro da função: %v", err)
	}
	if r.Saida != "parcial" || !strings.Contains(r.Erro, "root") {
		t.Errorf("resultado = %+v", r)
	}
}

func TestSaidaVaziaFicaExplicita(t *testing.T) {
	r, _ := Rodar(context.Background(), &executorFalso{}, "portas", time.Now())
	if r.Saida != "(sem saída)" {
		t.Errorf("saída = %q", r.Saida)
	}
}

func TestSaidaGrandeECortadaDoComeco(t *testing.T) {
	grande := strings.Repeat("linha antiga\n", 10000) + "ULTIMA\n"
	r, _ := Rodar(context.Background(), &executorFalso{saida: grande}, "jogo", time.Now())
	if len(r.Saida) > limiteSaida+100 || !strings.HasSuffix(r.Saida, "ULTIMA\n") || !strings.HasPrefix(r.Saida, "(saída grande") {
		t.Errorf("corte errado: tamanho %d, fim %q", len(r.Saida), r.Saida[len(r.Saida)-10:])
	}
}

func TestTodosOsComandosSaoSoLeitura(t *testing.T) {
	proibidos := []string{"rm ", "stop", "start", "restart", "reboot", "kill", "ufw allow", "ufw deny", "ufw delete", ">", "sudo", "tee "}
	vistos := map[string]bool{}
	for _, c := range Lista {
		if vistos[c.ID] {
			t.Errorf("id repetido: %s", c.ID)
		}
		vistos[c.ID] = true
		for _, p := range proibidos {
			texto := strings.ReplaceAll(c.comando, "2>/dev/null", "")
			if strings.Contains(texto, p) {
				t.Errorf("comando %s contém %q: %s", c.ID, p, c.comando)
			}
		}
	}
}

func TestMascarar(t *testing.T) {
	casos := []struct{ entrada, quer string }{
		{"conexão de 177.45.10.2 aceita", "conexão de IP-OCULTO aceita"},
		{"LISTEN 127.0.0.1:27015 e 0.0.0.0:16261", "LISTEN 127.0.0.1:27015 e 0.0.0.0:16261"},
		{"rede interna 172.31.5.9", "rede interna 172.31.5.9"},
		{"instância i-0abc1234def567890 no sg-0123abcd4567ef890", "instância i-OCULTO no sg-OCULTO"},
		{"arn:aws:iam::123456789012:role/x", "arn:aws:iam::NUMERO-OCULTO:role/x"},
		{"owner=76561198000000000", "owner=NUMERO-OCULTO"},
		{"host ip-172-31-5-9.sa-east-1.compute.internal", "host HOST-OCULTO"},
		{"Oct 14 18:58:15 LOG : Network", "Oct 14 18:58:15 LOG : Network"},
		{"2026-10-14T18:58:15-0300 SERVER STARTED", "2026-10-14T18:58:15-0300 SERVER STARTED"},
		{"de 2804:14c:65a1:8000::1a2b porta 5000", "de IP-OCULTO porta 5000"},
		{"escutando em [::1]:8080 e [::]:8080", "escutando em [::1]:8080 e [::]:8080"},
	}
	for _, c := range casos {
		if got := Mascarar(c.entrada); got != c.quer {
			t.Errorf("Mascarar(%q)\n = %q\nquer %q", c.entrada, got, c.quer)
		}
	}
}

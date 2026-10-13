package demo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Comandos copiados, como texto literal, das constantes do pacote server.
// Se o Servidor mudar um comando, o modo demonstração precisa acompanhar.
const (
	cmdTesteSSM       = "echo pronto"
	cmdEstadoServico  = "systemctl is-active zomboid.service || true"
	cmdIniciarServico = "systemctl start zomboid.service"
	cmdPararServico   = "systemctl stop zomboid.service"
	cmdContarBackups  = "grep -cF 'Backup concluido com sucesso' /var/log/pz-backup.log 2>/dev/null || true"
	cmdContarIniciou  = `journalctl -u zomboid.service --since "$(systemctl show -p ActiveEnterTimestamp --value zomboid.service)" --no-pager 2>/dev/null | grep -cF 'SERVER STARTED' || true`
)

const demoraCurta = 20 * time.Millisecond

func estado(t *testing.T, i *Instancia) string {
	t.Helper()
	e, err := i.EstadoDaInstancia(context.Background())
	if err != nil {
		t.Fatalf("EstadoDaInstancia: %v", err)
	}
	return e
}

func executar(t *testing.T, r *Remoto, comando string) string {
	t.Helper()
	saida, err := r.Executar(context.Background(), comando)
	if err != nil {
		t.Fatalf("Executar(%q): %v", comando, err)
	}
	return strings.TrimSpace(saida)
}

// instanciaLigada devolve uma instância já em "running".
func instanciaLigada(t *testing.T) *Instancia {
	t.Helper()
	i := NewInstancia(demoraCurta)
	if err := i.Ligar(context.Background()); err != nil {
		t.Fatalf("Ligar: %v", err)
	}
	time.Sleep(2 * demoraCurta)
	if e := estado(t, i); e != "running" {
		t.Fatalf("estado = %q, queria running", e)
	}
	return i
}

func TestInstanciaCicloCompleto(t *testing.T) {
	i := NewInstancia(demoraCurta)
	ctx := context.Background()

	if e := estado(t, i); e != "stopped" {
		t.Fatalf("estado inicial = %q, queria stopped", e)
	}

	if err := i.Ligar(ctx); err != nil {
		t.Fatalf("Ligar: %v", err)
	}
	if e := estado(t, i); e != "pending" {
		t.Errorf("logo após Ligar = %q, queria pending", e)
	}
	time.Sleep(2 * demoraCurta)
	if e := estado(t, i); e != "running" {
		t.Errorf("depois da demora = %q, queria running", e)
	}

	if err := i.Desligar(ctx); err != nil {
		t.Fatalf("Desligar: %v", err)
	}
	if e := estado(t, i); e != "stopping" {
		t.Errorf("logo após Desligar = %q, queria stopping", e)
	}
	time.Sleep(2 * demoraCurta)
	if e := estado(t, i); e != "stopped" {
		t.Errorf("depois da demora = %q, queria stopped", e)
	}
}

func TestInstanciaRecusaMudancaForaDeHora(t *testing.T) {
	i := NewInstancia(demoraCurta)
	if err := i.Desligar(context.Background()); err == nil {
		t.Error("Desligar com a instância desligada deveria falhar")
	}

	ligada := instanciaLigada(t)
	if err := ligada.Ligar(context.Background()); err == nil {
		t.Error("Ligar com a instância ligada deveria falhar")
	}
}

func TestRemotoComInstanciaDesligada(t *testing.T) {
	r := NewRemoto(NewInstancia(demoraCurta), demoraCurta, demoraCurta)

	for _, comando := range []string{cmdTesteSSM, cmdPararServico} {
		_, err := r.Executar(context.Background(), comando)
		if !errors.Is(err, ErrInstanciaDesligada) {
			t.Errorf("Executar(%q): erro = %v, queria ErrInstanciaDesligada", comando, err)
		}
	}
}

func TestRemotoSobeOJogo(t *testing.T) {
	r := NewRemoto(instanciaLigada(t), demoraCurta, demoraCurta)

	if s := executar(t, r, cmdTesteSSM); s != "pronto" {
		t.Errorf("teste SSM = %q, queria pronto", s)
	}
	if s := executar(t, r, cmdEstadoServico); s != "inactive" {
		t.Errorf("serviço antes = %q, queria inactive", s)
	}

	executar(t, r, cmdIniciarServico)
	if s := executar(t, r, cmdEstadoServico); s != "activating" {
		t.Errorf("serviço logo após start = %q, queria activating", s)
	}
	if s := executar(t, r, cmdContarIniciou); s != "0" {
		t.Errorf("SERVER STARTED antes de carregar = %q, queria 0", s)
	}

	time.Sleep(2 * demoraCurta)
	if s := executar(t, r, cmdEstadoServico); s != "active" {
		t.Errorf("serviço depois da demora = %q, queria active", s)
	}
	if s := executar(t, r, cmdContarIniciou); s != "1" {
		t.Errorf("SERVER STARTED depois de carregar = %q, queria 1", s)
	}
}

func TestRemotoPararFazBackup(t *testing.T) {
	r := NewRemoto(instanciaLigada(t), demoraCurta, demoraCurta)
	executar(t, r, cmdIniciarServico)
	time.Sleep(2 * demoraCurta)

	if s := executar(t, r, cmdContarBackups); s != "0" {
		t.Fatalf("backups antes = %q, queria 0", s)
	}
	executar(t, r, cmdPararServico)
	if s := executar(t, r, cmdContarBackups); s != "1" {
		t.Errorf("backups depois de parar = %q, queria 1", s)
	}
	if s := executar(t, r, cmdEstadoServico); s != "inactive" {
		t.Errorf("serviço depois de parar = %q, queria inactive", s)
	}

	// Parar de novo, com o serviço já parado, não inventa um backup.
	executar(t, r, cmdPararServico)
	if s := executar(t, r, cmdContarBackups); s != "1" {
		t.Errorf("backups depois de parar duas vezes = %q, queria 1", s)
	}
}

func TestRemotoPararRespeitaOContext(t *testing.T) {
	r := NewRemoto(instanciaLigada(t), demoraCurta, time.Hour)
	ctx, cancelar := context.WithTimeout(context.Background(), demoraCurta)
	defer cancelar()

	_, err := r.Executar(ctx, cmdPararServico)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("erro = %v, queria context.DeadlineExceeded", err)
	}
}

func TestRemotoComandoDesconhecido(t *testing.T) {
	r := NewRemoto(instanciaLigada(t), demoraCurta, demoraCurta)

	if _, err := r.Executar(context.Background(), "rm -rf /"); err == nil {
		t.Error("comando desconhecido deveria dar erro")
	}
}

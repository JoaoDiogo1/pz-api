package ociosidade

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/presenca"
	"github.com/JoaoDiogo1/pz-api/internal/server"
)

const limite = 30 * time.Minute

var inicio = time.Date(2026, 10, 13, 20, 0, 0, 0, time.UTC)

// relogio é um relógio manual: o teste anda o tempo com avancar.
type relogio struct{ t time.Time }

func (r *relogio) agora() time.Time        { return r.t }
func (r *relogio) avancar(d time.Duration) { r.t = r.t.Add(d) }

// presencaFalsa devolve uma foto montada pelo teste, sempre "agora" por padrão.
type presencaFalsa struct {
	r          *relogio
	jogadores  []string
	disponivel bool
	idade      time.Duration // quão velha é a foto
}

func (p *presencaFalsa) Atual() presenca.Foto {
	return presenca.Foto{Jogadores: p.jogadores, AtualizadoEm: p.r.agora().Add(-p.idade), Disponivel: p.disponivel}
}

// servidorFalso conta quantas vezes mandaram desligar.
type servidorFalso struct {
	mu          sync.Mutex
	estado      server.Estado
	erroStatus  error
	erroDesliga error
	desligou    int
	// continuaPronto: o estado demora a mudar depois do desligar (cache do status).
	continuaPronto bool
}

func (s *servidorFalso) Status(ctx context.Context) (server.Estado, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.estado, s.erroStatus
}

func (s *servidorFalso) IniciarDesligar() (jobs.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.erroDesliga != nil {
		return jobs.Job{}, s.erroDesliga
	}
	s.desligou++
	if !s.continuaPronto {
		s.estado = server.EstadoDesligando
	}
	return jobs.Job{ID: "job-1"}, nil
}

func montar() (*Vigia, *relogio, *presencaFalsa, *servidorFalso) {
	r := &relogio{t: inicio}
	p := &presencaFalsa{r: r, disponivel: true}
	s := &servidorFalso{estado: server.EstadoPronto}
	v := New(p, s, limite)
	v.agora = r.agora
	return v, r, p, s
}

// andar verifica a cada minuto durante d.
func andar(v *Vigia, r *relogio, d time.Duration) (desligou bool) {
	for passado := time.Duration(0); passado < d; passado += time.Minute {
		r.avancar(time.Minute)
		if v.Verificar(context.Background()) {
			desligou = true
		}
	}
	return desligou
}

func TestDesligaDepoisDoLimiteVazio(t *testing.T) {
	v, r, _, s := montar()
	v.Verificar(context.Background()) // começa a contar

	if andar(v, r, limite-time.Minute) {
		t.Fatalf("desligou antes de %s vazio", limite)
	}
	if !andar(v, r, time.Minute) {
		t.Fatalf("não desligou com %s vazio", limite)
	}
	if s.desligou != 1 {
		t.Errorf("desligou = %d, queria 1", s.desligou)
	}

	// Com o servidor já desligando, não manda desligar de novo.
	andar(v, r, 2*limite)
	if s.desligou != 1 {
		t.Errorf("depois de mais tempo: desligou = %d, queria 1", s.desligou)
	}
}

func TestNaoRepeteODesligarSeOEstadoDemoraAMudar(t *testing.T) {
	v, r, _, s := montar()
	s.continuaPronto = true
	v.Verificar(context.Background())
	andar(v, r, limite)

	// O status ainda diz "pronto" por um tempo; o vigia recomeça do zero e não
	// manda outro desligar a cada minuto.
	andar(v, r, limite-time.Minute)
	if s.desligou != 1 {
		t.Errorf("desligou = %d, queria 1", s.desligou)
	}
}

func TestJogadorQueEntraZeraAContagem(t *testing.T) {
	v, r, p, s := montar()
	v.Verificar(context.Background())
	andar(v, r, 20*time.Minute)

	p.jogadores = []string{"Diogo"}
	andar(v, r, time.Minute)
	p.jogadores = nil

	// Precisa de mais 30 min inteiros vazio, não só dos 10 que faltavam.
	if andar(v, r, limite-time.Minute) {
		t.Fatal("desligou somando o tempo de antes do jogador entrar")
	}
	if !andar(v, r, 2*time.Minute) || s.desligou != 1 {
		t.Errorf("não desligou depois de %s vazio de novo (desligou = %d)", limite, s.desligou)
	}
}

func TestSoContaComOJogoPronto(t *testing.T) {
	for _, estado := range []server.Estado{server.EstadoCarregando, server.EstadoLigando, server.EstadoDesligado, server.EstadoDesconhecido} {
		v, r, _, s := montar()
		s.estado = estado
		if andar(v, r, 2*limite) || s.desligou != 0 {
			t.Errorf("estado %s: desligou com o jogo não pronto", estado)
		}
	}
}

func TestNaDuvidaNaoDesliga(t *testing.T) {
	casos := map[string]func(*presencaFalsa, *servidorFalso){
		"erro no status":        func(p *presencaFalsa, s *servidorFalso) { s.erroStatus = errors.New("ssm fora") },
		"presença indisponível": func(p *presencaFalsa, s *servidorFalso) { p.disponivel = false },
		"foto velha":            func(p *presencaFalsa, s *servidorFalso) { p.idade = 3 * time.Minute },
	}
	for nome, estragar := range casos {
		t.Run(nome, func(t *testing.T) {
			v, r, p, s := montar()
			estragar(p, s)
			if andar(v, r, 2*limite) || s.desligou != 0 {
				t.Errorf("desligou sem ter certeza (desligou = %d)", s.desligou)
			}
		})
	}
}

func TestDuvidaNoMeioZeraAContagem(t *testing.T) {
	v, r, p, _ := montar()
	v.Verificar(context.Background())
	andar(v, r, 25*time.Minute)

	p.disponivel = false // o RCON falhou por um minuto
	andar(v, r, time.Minute)
	p.disponivel = true

	if andar(v, r, 10*time.Minute) {
		t.Fatal("desligou somando tempo de antes da falha da presença")
	}
}

func TestFalhaAoDesligarTentaDeNovo(t *testing.T) {
	v, r, _, s := montar()
	s.erroDesliga = errors.New("já existe um job em andamento")
	v.Verificar(context.Background())
	if andar(v, r, limite+time.Minute) {
		t.Fatal("disse que desligou, mas o IniciarDesligar falhou")
	}

	s.erroDesliga = nil
	if !andar(v, r, time.Minute) || s.desligou != 1 {
		t.Errorf("não tentou de novo depois que o erro passou (desligou = %d)", s.desligou)
	}
}

func TestRodarParaComOContext(t *testing.T) {
	v, _, _, _ := montar()
	ctx, cancelar := context.WithCancel(context.Background())
	terminou := make(chan struct{})
	go func() {
		v.Rodar(ctx, time.Millisecond)
		close(terminou)
	}()
	time.Sleep(10 * time.Millisecond)
	cancelar()
	select {
	case <-terminou:
	case <-time.After(2 * time.Second):
		t.Fatal("Rodar não parou depois de cancelar o context")
	}
}

type anotadorFalso struct{ linhas []string }

func (a *anotadorFalso) Registrar(quem, tipo, detalhe string) {
	a.linhas = append(a.linhas, quem+"|"+tipo+"|"+detalhe)
}

func TestDesligarPorOciosidadeEAnotado(t *testing.T) {
	v, r, _, _ := montar()
	a := &anotadorFalso{}
	v.AnotarEventosEm(a)
	v.Verificar(context.Background())
	andar(v, r, limite)

	if len(a.linhas) != 1 || a.linhas[0] != "vigia|desligar|servidor pronto e vazio há "+limite.String() {
		t.Errorf("anotações = %q", a.linhas)
	}
}

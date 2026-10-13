// Package demo finge a instância EC2 e o servidor do jogo, para usar a API e o
// painel sem AWS. Nada aqui chama a rede: tudo é estado em memória com demoras
// fingidas.
package demo

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrInstanciaDesligada imita o SSM sem resposta quando a máquina não está ligada.
var ErrInstanciaDesligada = errors.New("modo demonstração: instância não está ligada, agente SSM indisponível")

// Instancia finge a máquina EC2 (implementa server.ClienteInstancia).
// Ligar passa por "pending" e Desligar por "stopping", cada um durante a demora.
type Instancia struct {
	demora time.Duration

	mu      sync.Mutex
	estado  string
	proximo string
	mudaEm  time.Time
}

// NewInstancia cria uma instância fingida, desligada.
func NewInstancia(demora time.Duration) *Instancia {
	return &Instancia{demora: demora, estado: "stopped"}
}

// EstadoDaInstancia devolve o estado no formato da AWS ("stopped", "pending"...).
func (i *Instancia) EstadoDaInstancia(ctx context.Context) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.estadoAtual(), nil
}

// Ligar começa a ligar uma instância desligada.
func (i *Instancia) Ligar(ctx context.Context) error {
	return i.mudar("stopped", "pending", "running")
}

// Desligar começa a desligar uma instância ligada.
func (i *Instancia) Desligar(ctx context.Context) error {
	return i.mudar("running", "stopping", "stopped")
}

func (i *Instancia) mudar(exigido, transicao, final string) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if atual := i.estadoAtual(); atual != exigido {
		return errors.New("modo demonstração: instância está " + atual + ", esperava " + exigido)
	}
	i.estado = transicao
	i.proximo = final
	i.mudaEm = time.Now().Add(i.demora)
	return nil
}

// estadoAtual conclui a transição em andamento quando a demora já passou.
// Precisa ser chamado com o mutex travado.
func (i *Instancia) estadoAtual() string {
	if i.proximo != "" && !time.Now().Before(i.mudaEm) {
		i.estado = i.proximo
		i.proximo = ""
	}
	return i.estado
}

// Remoto finge os comandos que o Servidor manda pelo SSM (implementa
// server.ExecutorRemoto): o serviço do jogo, o log do jogo e o log do backup.
type Remoto struct {
	instancia    *Instancia
	demoraJogo   time.Duration
	demoraBackup time.Duration

	mu       sync.Mutex
	servico  string // "inactive", "activating" ou "active"
	prontoEm time.Time
	backups  int
}

// NewRemoto cria o executor fingido. demoraJogo é o tempo de "carregar o
// mundo"; demoraBackup é quanto o systemctl stop demora (o backup roda nele).
func NewRemoto(instancia *Instancia, demoraJogo, demoraBackup time.Duration) *Remoto {
	return &Remoto{
		instancia:    instancia,
		demoraJogo:   demoraJogo,
		demoraBackup: demoraBackup,
		servico:      "inactive",
	}
}

// Executar reconhece os comandos do Servidor pelo conteúdo e responde como o
// servidor real responderia. Comando desconhecido é erro, de propósito.
func (r *Remoto) Executar(ctx context.Context, comando string) (string, error) {
	if strings.Contains(comando, "systemctl stop") {
		return r.pararComBackup(ctx)
	}
	return r.responder(ctx, comando)
}

// responder trata os comandos rápidos, todos com o mutex travado do início ao fim.
func (r *Remoto) responder(ctx context.Context, comando string) (string, error) {
	ligada := r.instanciaLigada(ctx)

	r.mu.Lock()
	defer r.mu.Unlock()

	if !ligada {
		r.servico = "inactive"
		return "", ErrInstanciaDesligada
	}
	if r.servico == "activating" && !time.Now().Before(r.prontoEm) {
		r.servico = "active"
	}

	switch {
	case comando == "echo pronto":
		return "pronto\n", nil

	case strings.Contains(comando, "systemctl is-active"):
		return r.servico + "\n", nil

	case strings.Contains(comando, "systemctl start"):
		if r.servico == "inactive" {
			r.servico = "activating"
			r.prontoEm = time.Now().Add(r.demoraJogo)
		}
		return "", nil

	case strings.Contains(comando, "journalctl"):
		if r.servico == "active" {
			return "1\n", nil
		}
		return "0\n", nil

	case strings.Contains(comando, "pz-backup.log"):
		return strconv.Itoa(r.backups) + "\n", nil

	default:
		return "", errors.New("modo demonstração: comando não reconhecido: " + comando)
	}
}

// pararComBackup imita o systemctl stop do servidor real, que só volta depois
// que o backup (ExecStopPost) termina. Espera sem segurar o mutex.
func (r *Remoto) pararComBackup(ctx context.Context) (string, error) {
	if !r.instanciaLigada(ctx) {
		return "", ErrInstanciaDesligada
	}

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(r.demoraBackup):
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.servico != "inactive" {
		r.servico = "inactive"
		r.backups++
	}
	return "", nil
}

func (r *Remoto) instanciaLigada(ctx context.Context) bool {
	estado, _ := r.instancia.EstadoDaInstancia(ctx)
	return estado == "running"
}

// JogoAtivo diz se o jogo fingido já terminou de carregar. É o que a presença
// de demonstração consulta para saber se há alguém "online".
func (r *Remoto) JogoAtivo() bool {
	ligada := r.instanciaLigada(context.Background())

	r.mu.Lock()
	defer r.mu.Unlock()
	if !ligada {
		return false
	}
	if r.servico == "activating" && !time.Now().Before(r.prontoEm) {
		r.servico = "active"
	}
	return r.servico == "active"
}

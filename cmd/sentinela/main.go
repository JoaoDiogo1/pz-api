// Comando sentinela: a Lambda de segurança, chamada 6 vezes por dia pelo
// agendador da AWS. Só roda como Lambda (precisa de AWS_LAMBDA_RUNTIME_API).
//
// Variáveis: PZ_INSTANCE_ID (máquina do jogo), SENTINELA_DOMINIO (endereço do
// CloudFront, sem https) e SENTINELA_DESLIGAR_DEPOIS (padrão 6h).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/JoaoDiogo1/pz-api/internal/aws"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/lambdaurl"
	"github.com/JoaoDiogo1/pz-api/internal/sentinela"
	"github.com/JoaoDiogo1/pz-api/internal/server"
)

const (
	alertaDepois         = time.Hour
	desligarDepoisPadrao = 6 * time.Hour
	intervaloJob         = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	api := os.Getenv("AWS_LAMBDA_RUNTIME_API")
	if api == "" {
		return errors.New("a sentinela só roda como função Lambda (falta AWS_LAMBDA_RUNTIME_API)")
	}
	instanceID := os.Getenv("PZ_INSTANCE_ID")
	dominio := os.Getenv("SENTINELA_DOMINIO")
	if instanceID == "" || dominio == "" {
		return errors.New("PZ_INSTANCE_ID e SENTINELA_DOMINIO precisam estar definidas")
	}
	desligarDepois, err := lerDesligarDepois()
	if err != nil {
		return err
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	cfg, err := config.LoadDefaultConfig(ctx) // região e credenciais vêm da própria Lambda
	if err != nil {
		return fmt.Errorf("erro ao carregar configuração da AWS: %w", err)
	}
	clienteEC2 := ec2.NewFromConfig(cfg)
	servidor := server.NewServidor(aws.NewEC2(clienteEC2, instanceID), aws.NewSSM(ssm.NewFromConfig(cfg), instanceID), jobs.NewRegistro())

	s := sentinela.New(
		maquinaEC2{cliente: clienteEC2, id: instanceID},
		sentinela.SaudeHTTP{Dominio: dominio, Cliente: &http.Client{Timeout: 10 * time.Second}},
		desligadorServidor{servidor: servidor},
		alertaDepois, desligarDepois,
	)

	return lambdaurl.ServirEventos(ctx, api, func(ctx context.Context, _ []byte) (any, error) {
		r, err := s.Verificar(ctx)
		log.Printf("sentinela: %s (ligada há %s)", r.Situacao, r.LigadaHa)
		return r, err
	})
}

func lerDesligarDepois() (time.Duration, error) {
	valor := os.Getenv("SENTINELA_DESLIGAR_DEPOIS")
	if valor == "" {
		return desligarDepoisPadrao, nil
	}
	d, err := time.ParseDuration(valor)
	if err != nil || d <= alertaDepois {
		return 0, fmt.Errorf("SENTINELA_DESLIGAR_DEPOIS inválida (%q): use algo como 6h (maior que %s)", valor, alertaDepois)
	}
	return d, nil
}

// maquinaEC2 lê o estado e o horário em que a máquina foi ligada (LaunchTime).
type maquinaEC2 struct {
	cliente *ec2.Client
	id      string
}

func (m maquinaEC2) EstadoEInicio(ctx context.Context) (string, time.Time, error) {
	saida, err := m.cliente.DescribeInstances(ctx, &ec2.DescribeInstancesInput{InstanceIds: []string{m.id}})
	if err != nil {
		return "", time.Time{}, err
	}
	if len(saida.Reservations) == 0 || len(saida.Reservations[0].Instances) == 0 {
		return "", time.Time{}, fmt.Errorf("instância %s não encontrada", m.id)
	}
	inst := saida.Reservations[0].Instances[0]

	var estado string
	if inst.State != nil {
		estado = string(inst.State.Name)
	}
	var inicio time.Time
	if inst.LaunchTime != nil {
		inicio = *inst.LaunchTime
	}
	return estado, inicio, nil
}

// desligadorServidor usa o mesmo desligar do painel (para o jogo, confirma o
// backup no log e só então desliga a máquina) e espera o job terminar.
type desligadorServidor struct {
	servidor *server.Servidor
}

func (d desligadorServidor) DesligarComBackup(ctx context.Context) error {
	job, err := d.servidor.IniciarDesligar()
	if err != nil {
		return err
	}

	t := time.NewTicker(intervaloJob)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("o desligamento não terminou a tempo (job %s)", job.ID)
		case <-t.C:
		}
		atual, err := d.servidor.BuscarJob(job.ID)
		if err != nil {
			return err
		}
		switch atual.Estado {
		case jobs.EstadoConcluido:
			return nil
		case jobs.EstadoFalhou:
			return errors.New(atual.Mensagem)
		}
	}
}

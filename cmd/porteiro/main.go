// Comando porteiro: a página que liga o servidor do jogo quando ele está
// desligado (só o admin, com senha).
//
//	go run ./cmd/porteiro gerar-hash    pede a senha de admin (sem eco) e imprime o hash bcrypt
//	go run ./cmd/porteiro               serve a página em :8081 (PORTEIRO_SENHA_HASH obrigatória)
//
// PORTEIRO_SEGREDO_ORIGEM (opcional; na AWS o Terraform preenche): o valor do
// cabeçalho secreto que o CloudFront acrescenta. Com ela, quem chama a Lambda
// direto, sem passar pelo CloudFront, recebe 403.
//
// Com PZ_DEMO=true usa a instância de mentira; sem ela, a máquina real
// (PZ_INSTANCE_ID, AWS_REGION, AWS_PROFILE). Na AWS, o mesmo binário (com o
// nome bootstrap) roda como função Lambda: a própria AWS define
// AWS_LAMBDA_RUNTIME_API, e aí ele atende pela Runtime API em vez da porta.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"

	"github.com/JoaoDiogo1/pz-api/internal/aws"
	"github.com/JoaoDiogo1/pz-api/internal/demo"
	"github.com/JoaoDiogo1/pz-api/internal/lambdaurl"
	"github.com/JoaoDiogo1/pz-api/internal/origem"
	"github.com/JoaoDiogo1/pz-api/internal/porteiro"
)

const (
	enderecoLocal       = ":8081"
	tamanhoMinimoSenha  = 12
	demoraInstanciaDemo = 10 * time.Second
	prazoDesligamento   = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "gerar-hash" {
		return gerarHash()
	}

	hash := os.Getenv("PORTEIRO_SENHA_HASH")
	if hash == "" {
		return errors.New("PORTEIRO_SENHA_HASH não definida (gere com: go run ./cmd/porteiro gerar-hash)")
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	instancia, err := escolherInstancia(ctx)
	if err != nil {
		return err
	}

	var opcoes []porteiro.Opcao
	if segredo := os.Getenv("PORTEIRO_SEGREDO_ORIGEM"); segredo != "" {
		if len(segredo) < origem.TamanhoMinimo {
			return fmt.Errorf("PORTEIRO_SEGREDO_ORIGEM curta demais: use pelo menos %d caracteres", origem.TamanhoMinimo)
		}
		opcoes = append(opcoes, porteiro.ComSegredoOrigem(segredo))
	} else {
		log.Println("porteiro sem cabeçalho secreto (PORTEIRO_SEGREDO_ORIGEM vazia): aceita pedidos de qualquer origem")
	}

	p, err := porteiro.New(instancia, []byte(hash), opcoes...)
	if err != nil {
		return err
	}

	if api := os.Getenv("AWS_LAMBDA_RUNTIME_API"); api != "" {
		log.Println("porteiro rodando como função Lambda")
		return lambdaurl.Servir(ctx, api, p.Rotas())
	}

	ouvinte, err := net.Listen("tcp", enderecoLocal)
	if err != nil {
		return fmt.Errorf("erro ao abrir a porta %s: %w", enderecoLocal, err)
	}
	srv := &http.Server{Handler: p.Rotas(), ReadHeaderTimeout: 10 * time.Second}

	erroServidor := make(chan error, 1)
	go func() { erroServidor <- srv.Serve(ouvinte) }()
	log.Printf("porteiro ouvindo em %s", ouvinte.Addr())

	select {
	case err := <-erroServidor:
		return fmt.Errorf("erro no servidor HTTP: %w", err)
	case <-ctx.Done():
	}

	ctxDesligar, cancelar := context.WithTimeout(context.Background(), prazoDesligamento)
	defer cancelar()
	return srv.Shutdown(ctxDesligar)
}

// escolherInstancia: a de mentira com PZ_DEMO=true, a real (EC2) sem ela.
func escolherInstancia(ctx context.Context) (porteiro.Instancia, error) {
	if valor := os.Getenv("PZ_DEMO"); valor != "" {
		demoLigado, err := strconv.ParseBool(valor)
		if err != nil {
			return nil, fmt.Errorf("PZ_DEMO inválida (%q): use true ou false", valor)
		}
		if demoLigado {
			log.Println("MODO DEMONSTRAÇÃO: instância de mentira, nada é enviado à AWS")
			return demo.NewInstancia(demoraInstanciaDemo), nil
		}
	}

	instanceID := os.Getenv("PZ_INSTANCE_ID")
	if instanceID == "" {
		return nil, errors.New("variável PZ_INSTANCE_ID não definida (ou use PZ_DEMO=true)")
	}
	regiao := os.Getenv("AWS_REGION")
	if regiao == "" {
		regiao = "sa-east-1"
	}
	opcoes := []func(*config.LoadOptions) error{config.WithRegion(regiao)}
	if perfil := os.Getenv("AWS_PROFILE"); perfil != "" {
		opcoes = append(opcoes, config.WithSharedConfigProfile(perfil))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opcoes...)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configuração da AWS: %w", err)
	}
	return aws.NewEC2(ec2.NewFromConfig(cfg), instanceID), nil
}

// gerarHash pede a senha de admin duas vezes, sem mostrar o que é digitado, e
// imprime só o hash bcrypt na saída (as perguntas vão para o terminal).
func gerarHash() error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("gerar-hash precisa ser rodado direto no terminal (a senha é digitada sem eco)")
	}

	fmt.Fprint(os.Stderr, "Senha de admin do porteiro: ")
	senha, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return fmt.Errorf("ler a senha: %w", err)
	}
	if len(senha) < tamanhoMinimoSenha {
		return fmt.Errorf("a senha precisa ter pelo menos %d caracteres", tamanhoMinimoSenha)
	}

	fmt.Fprint(os.Stderr, "Confirme a senha: ")
	confirmacao, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return fmt.Errorf("ler a confirmação: %w", err)
	}
	if !bytes.Equal(senha, confirmacao) {
		return errors.New("as senhas não conferem")
	}

	hash, err := bcrypt.GenerateFromPassword(senha, bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("gerar o hash: %w", err)
	}
	fmt.Println(string(hash))
	return nil
}

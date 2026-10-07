package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/aws"
	pzhttp "github.com/JoaoDiogo1/pz-api/internal/http"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

func main() {
	ctx := context.Background()

	instanceID := os.Getenv("PZ_INSTANCE_ID")
	if instanceID == "" {
		log.Fatal("variável PZ_INSTANCE_ID não definida")
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "sa-east-1"
	}

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	if profile := os.Getenv("AWS_PROFILE"); profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		log.Fatalf("erro ao carregar configuração da AWS: %v", err)
	}

	client := ec2.NewFromConfig(cfg)
	instancia := aws.NewEC2(client, instanceID)
	ssmClient := ssm.NewFromConfig(cfg)
	remoto := aws.NewSSM(ssmClient, instanceID)
	registro := jobs.NewRegistro()
	servidor := server.NewServidor(instancia, remoto, registro)

	caminhoDB := os.Getenv("PZ_DB_PATH")
	if caminhoDB == "" {
		caminhoDB = "pz-api.db"
	}

	s, err := store.Open(caminhoDB)
	if err != nil {
		log.Fatalf("erro ao abrir banco: %v", err)
	}
	defer s.Close()

	if err := s.CriarTabelas(ctx); err != nil {
		log.Fatalf("erro ao criar tabelas: %v", err)
	}

	usuarios := auth.NewGerenciadorUsuarios(s)
	handlers := pzhttp.NewHandlers(servidor, usuarios)

	http.HandleFunc("/login", handlers.Login)
	http.HandleFunc("/status", handlers.RequerAutenticacao(handlers.Status))
	http.HandleFunc("/me", handlers.RequerAutenticacao(handlers.Me))

	addr := ":8080"
	log.Printf("pz-api ouvindo em %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("erro ao subir servidor HTTP: %v", err)
	}
}

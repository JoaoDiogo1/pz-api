package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"

	"github.com/JoaoDiogo1/pz-api/internal/aws"
	pzhttp "github.com/JoaoDiogo1/pz-api/internal/http"
	"github.com/JoaoDiogo1/pz-api/internal/server"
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
	servidor := server.NewServidor(instancia)
	handlers := pzhttp.NewHandlers(servidor)

	http.HandleFunc("/status", handlers.Status)

	addr := ":8080"
	log.Printf("pz-api ouvindo em %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("erro ao subir servidor HTTP: %v", err)
	}
}

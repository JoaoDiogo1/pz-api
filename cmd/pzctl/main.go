package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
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

	out, err := client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{instanceID},
	})
	if err != nil {
		log.Fatalf("erro ao consultar a instância: %v", err)
	}

	if len(out.Reservations) == 0 || len(out.Reservations[0].Instances) == 0 {
		log.Fatalf("instância %s não encontrada", instanceID)
	}

	instance := out.Reservations[0].Instances[0]
	fmt.Printf("instância: %s\n", instanceID)
	fmt.Printf("estado:    %s\n", instance.State.Name)
}

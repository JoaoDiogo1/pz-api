package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

type EC2 struct {
	client     *ec2.Client
	instanceID string
}

func NewEC2(client *ec2.Client, instanceID string) *EC2 {
	return &EC2{
		client:     client,
		instanceID: instanceID,
	}
}

func (e *EC2) EstadoDaInstancia(ctx context.Context) (string, error) {
	out, err := e.client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{e.instanceID},
	})
	if err != nil {
		return "", fmt.Errorf("consultar instância: %w", err)
	}

	if len(out.Reservations) == 0 || len(out.Reservations[0].Instances) == 0 {
		return "", fmt.Errorf("instância %s não encontrada", e.instanceID)
	}

	estado := out.Reservations[0].Instances[0].State
	if estado == nil {
		return "", fmt.Errorf("instância %s sem estado na resposta", e.instanceID)
	}

	return string(estado.Name), nil
}

func (e *EC2) Ligar(ctx context.Context) error {
	_, err := e.client.StartInstances(ctx, &ec2.StartInstancesInput{
		InstanceIds: []string{e.instanceID},
	})
	if err != nil {
		return fmt.Errorf("ligar instância %s: %w", e.instanceID, err)
	}

	return nil
}

func (e *EC2) Desligar(ctx context.Context) error {
	_, err := e.client.StopInstances(ctx, &ec2.StopInstancesInput{
		InstanceIds: []string{e.instanceID},
	})
	if err != nil {
		return fmt.Errorf("desligar instância %s: %w", e.instanceID, err)
	}

	return nil
}

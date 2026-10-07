package aws

import (
	"context"
	"errors"
	"fmt"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

const intervaloConsulta = 2 * time.Second

type SSM struct {
	client     *ssm.Client
	instanceID string
}

func NewSSM(client *ssm.Client, instanceID string) *SSM {
	return &SSM{
		client:     client,
		instanceID: instanceID,
	}
}

func (s *SSM) Executar(ctx context.Context, comando string) (string, error) {
	enviado, err := s.client.SendCommand(ctx, &ssm.SendCommandInput{
		InstanceIds:  []string{s.instanceID},
		DocumentName: awssdk.String("AWS-RunShellScript"),
		Parameters:   map[string][]string{"commands": {comando}},
	})
	if err != nil {
		return "", fmt.Errorf("enviar comando: %w", err)
	}
	if enviado.Command == nil || enviado.Command.CommandId == nil {
		return "", errors.New("resposta do SSM sem id de comando")
	}
	idComando := enviado.Command.CommandId

	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("aguardar comando %s: %w", *idComando, ctx.Err())
		case <-time.After(intervaloConsulta):
		}

		out, err := s.client.GetCommandInvocation(ctx, &ssm.GetCommandInvocationInput{
			CommandId:  idComando,
			InstanceId: awssdk.String(s.instanceID),
		})
		if err != nil {
			var naoExiste *types.InvocationDoesNotExist
			if errors.As(err, &naoExiste) {
				continue
			}
			return "", fmt.Errorf("consultar comando %s: %w", *idComando, err)
		}

		switch out.Status {
		case types.CommandInvocationStatusSuccess:
			return awssdk.ToString(out.StandardOutputContent), nil
		case types.CommandInvocationStatusPending,
			types.CommandInvocationStatusInProgress,
			types.CommandInvocationStatusDelayed:
			continue
		default:
			return awssdk.ToString(out.StandardOutputContent), fmt.Errorf(
				"comando terminou com status %s: %s",
				out.Status, awssdk.ToString(out.StandardErrorContent),
			)
		}
	}
}

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/jobs"
)

type remotoDoJogo struct {
	falhasAgente  int
	estadoServico string
	erroIniciar   error
	iniciouApos   int
	luaNetApos    int

	consultasIniciou int
	consultasLuaNet  int
	comandos         []string
}

func (r *remotoDoJogo) Executar(ctx context.Context, comando string) (string, error) {
	r.comandos = append(r.comandos, comando)

	switch comando {
	case comandoTesteSSM:
		if r.falhasAgente > 0 {
			r.falhasAgente--
			return "", errors.New("instância ainda não registrada no SSM")
		}

		return "pronto\n", nil
	case comandoEstadoServico:
		return r.estadoServico, nil
	case comandoIniciarServico:
		return "", r.erroIniciar
	case comandoContarNoLog(marcadorServidorIniciou):
		r.consultasIniciou++

		return contagemApos(r.consultasIniciou, r.iniciouApos), nil
	case comandoContarNoLog(marcadorLuaNetPronto):
		r.consultasLuaNet++

		return contagemApos(r.consultasLuaNet, r.luaNetApos), nil
	default:
		return "", fmt.Errorf("comando inesperado: %q", comando)
	}
}

func (r *remotoDoJogo) executou(comando string) bool {
	return slices.Contains(r.comandos, comando)
}

func contagemApos(consulta, apos int) string {
	if consulta > apos {
		return "1\n"
	}

	return "0\n"
}

func TestIniciarJogo(t *testing.T) {
	const nunca = 1 << 30

	casos := []struct {
		nome        string
		remoto      *remotoDoJogo
		limite      time.Duration
		erroTem     string
		deveIniciar bool
	}{
		{
			nome: "agente demora e serviço parado",
			remoto: &remotoDoJogo{
				falhasAgente:  3,
				estadoServico: "inactive\n",
				iniciouApos:   2,
				luaNetApos:    4,
			},
			limite:      2 * time.Second,
			deveIniciar: true,
		},
		{
			nome:   "serviço já ativo",
			remoto: &remotoDoJogo{estadoServico: "active\n"},
			limite: 2 * time.Second,
		},
		{
			nome:        "serviço em failed é religado",
			remoto:      &remotoDoJogo{estadoServico: "failed\n"},
			limite:      2 * time.Second,
			deveIniciar: true,
		},
		{
			nome:    "estado estranho",
			remoto:  &remotoDoJogo{estadoServico: "deactivating\n"},
			limite:  2 * time.Second,
			erroTem: "tente novamente",
		},
		{
			nome: "erro ao iniciar o serviço",
			remoto: &remotoDoJogo{
				estadoServico: "inactive\n",
				erroIniciar:   errors.New("unidade mascarada"),
			},
			limite:      2 * time.Second,
			erroTem:     "iniciar serviço do jogo",
			deveIniciar: true,
		},
		{
			nome: "jogo nunca termina de carregar",
			remoto: &remotoDoJogo{
				estadoServico: "active\n",
				luaNetApos:    nunca,
			},
			limite:  50 * time.Millisecond,
			erroTem: "esperar o jogo carregar",
		},
		{
			nome:    "agente nunca registra",
			remoto:  &remotoDoJogo{falhasAgente: nunca},
			limite:  50 * time.Millisecond,
			erroTem: "esperar agente SSM",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			s := NewServidor(&clienteFalso{}, caso.remoto, jobs.NewRegistro())
			s.intervalo = time.Millisecond

			job, err := s.registro.Criar("ligar")
			if err != nil {
				t.Fatalf("Criar() erro = %v", err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), caso.limite)
			defer cancel()

			err = s.iniciarJogo(ctx, job.ID)

			if caso.erroTem == "" {
				if err != nil {
					t.Fatalf("iniciarJogo() erro = %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("iniciarJogo() sem erro, quer algo contendo %q", caso.erroTem)
				}
				if !strings.Contains(err.Error(), caso.erroTem) {
					t.Errorf("erro = %q, quer algo contendo %q", err.Error(), caso.erroTem)
				}
			}

			if caso.remoto.executou(comandoIniciarServico) != caso.deveIniciar {
				t.Errorf("serviço iniciado = %v, quer %v", caso.remoto.executou(comandoIniciarServico), caso.deveIniciar)
			}
		})
	}
}

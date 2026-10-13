package demo_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/demo"
	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
)

// O log fingido precisa passar pelo parser real: se o formato do parser mudar
// (AJUSTAR), este teste avisa que o modo demonstração também precisa mudar.
func TestFonteLogDemoPassaPeloParserReal(t *testing.T) {
	texto, validoAte, err := demo.NewFonteLog().LerLog(context.Background())
	if err != nil {
		t.Fatalf("LerLog: %v", err)
	}

	eventos, descartadas, err := estatisticas.ParsearLog(strings.NewReader(texto), time.UTC)
	if err != nil {
		t.Fatalf("ParsearLog: %v", err)
	}
	if descartadas != 0 || len(eventos) != 12 {
		t.Fatalf("eventos = %d, descartadas = %d; queria 12 e 0", len(eventos), descartadas)
	}

	est := estatisticas.Agregar(eventos, validoAte)
	if len(est.Jogadores) != 4 || est.TotalSessoes != 6 {
		t.Errorf("jogadores = %d, sessões = %d; queria 4 e 6", len(est.Jogadores), est.TotalSessoes)
	}
	if est.Jogadores[0].Jogador != "Diogo" || est.Jogadores[0].MinutosJogados != 315 {
		t.Errorf("primeiro = %+v, queria Diogo com 315 minutos", est.Jogadores[0])
	}
	for _, r := range est.Jogadores {
		if r.Online {
			t.Errorf("%s aparece online; as sessões do demo são todas encerradas", r.Jogador)
		}
	}
}

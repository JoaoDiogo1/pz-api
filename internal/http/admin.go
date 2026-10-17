package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/custos"
	"github.com/JoaoDiogo1/pz-api/internal/diagnostico"
	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	"github.com/JoaoDiogo1/pz-api/internal/logjogo"
	"github.com/JoaoDiogo1/pz-api/internal/maquina"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// Peças do painel de admin. Todas opcionais: sem a peça, a rota responde 503
// dizendo o que falta configurar.

// LeitorSaude lê a saúde da máquina (pacote maquina).
type LeitorSaude interface {
	Ler() (maquina.Saude, error)
}

// Eventos anota e lista o histórico (pacote eventos).
type Eventos interface {
	Registrar(quem, tipo, detalhe string)
	Listar(ctx context.Context, limite int) ([]eventos.Evento, error)
}

// LeitorGasto devolve o gasto do mês (pacote custos).
type LeitorGasto interface {
	Atual(ctx context.Context) (custos.Gasto, error)
}

// ComSaude liga GET /maquina (qualquer usuário logado vê a saúde da máquina).
func ComSaude(l LeitorSaude) Opcao { return func(h *Handlers) { h.saude = l } }

// ComDiagnostico liga GET /admin/diagnostico e /admin/diagnostico/{id}.
func ComDiagnostico(e diagnostico.Executor) Opcao { return func(h *Handlers) { h.diagnostico = e } }

// ComLogJogo liga GET /admin/log-jogo.
func ComLogJogo(l *logjogo.Leitor) Opcao { return func(h *Handlers) { h.logJogo = l } }

// ComEventos liga GET /admin/eventos e passa a anotar quem ligou e desligou.
func ComEventos(e Eventos) Opcao { return func(h *Handlers) { h.eventos = e } }

// ComGasto liga GET /admin/gasto.
func ComGasto(g LeitorGasto) Opcao { return func(h *Handlers) { h.gasto = g } }

func (h *Handlers) anotar(r *http.Request, tipo, detalhe string) {
	if h.eventos == nil {
		return
	}
	quem := "painel"
	if u, ok := r.Context().Value(chaveUsuario).(*store.Usuario); ok {
		quem = u.Username
	}
	h.eventos.Registrar(quem, tipo, detalhe)
}

func (h *Handlers) SaudeDaMaquina(w http.ResponseWriter, r *http.Request) {
	if h.saude == nil {
		http.Error(w, "saúde da máquina não configurada", http.StatusServiceUnavailable)
		return
	}
	s, err := h.saude.Ler()
	if err != nil {
		log.Printf("saúde da máquina: %v", err)
		http.Error(w, "não deu para ler a saúde da máquina", http.StatusInternalServerError)
		return
	}
	responderJSON(w, http.StatusOK, s)
}

func (h *Handlers) ListarDiagnosticos(w http.ResponseWriter, r *http.Request) {
	if h.diagnostico == nil {
		http.Error(w, "diagnóstico não configurado", http.StatusServiceUnavailable)
		return
	}
	responderJSON(w, http.StatusOK, diagnostico.Lista)
}

func (h *Handlers) RodarDiagnostico(w http.ResponseWriter, r *http.Request) {
	if h.diagnostico == nil {
		http.Error(w, "diagnóstico não configurado", http.StatusServiceUnavailable)
		return
	}
	resultado, err := diagnostico.Rodar(r.Context(), h.diagnostico, r.PathValue("id"), time.Now())
	if errors.Is(err, diagnostico.ErrComandoDesconhecido) {
		http.Error(w, "comando de diagnóstico desconhecido", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "erro ao rodar o diagnóstico", http.StatusInternalServerError)
		return
	}
	responderJSON(w, http.StatusOK, resultado)
}

func (h *Handlers) LogDoJogo(w http.ResponseWriter, r *http.Request) {
	if h.logJogo == nil {
		http.Error(w, "log do jogo não configurado (PZ_LOG_CONSOLE)", http.StatusServiceUnavailable)
		return
	}
	desde := int64(-1)
	if v := r.URL.Query().Get("desde"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			http.Error(w, "desde inválido: use um número", http.StatusBadRequest)
			return
		}
		desde = n
	}
	trecho, err := h.logJogo.Ler(desde)
	if err != nil {
		log.Printf("log do jogo: %v", err)
		http.Error(w, "log do jogo indisponível agora", http.StatusServiceUnavailable)
		return
	}
	responderJSON(w, http.StatusOK, trecho)
}

func (h *Handlers) ListarEventos(w http.ResponseWriter, r *http.Request) {
	if h.eventos == nil {
		http.Error(w, "histórico de eventos não configurado", http.StatusServiceUnavailable)
		return
	}
	limite := 50
	if v := r.URL.Query().Get("limite"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			http.Error(w, "limite inválido: use de 1 a 200", http.StatusBadRequest)
			return
		}
		limite = n
	}
	lista, err := h.eventos.Listar(r.Context(), limite)
	if err != nil {
		log.Printf("listar eventos: %v", err)
		http.Error(w, "erro ao listar os eventos", http.StatusInternalServerError)
		return
	}
	responderJSON(w, http.StatusOK, lista)
}

func (h *Handlers) GastoDoMes(w http.ResponseWriter, r *http.Request) {
	if h.gasto == nil {
		http.Error(w, "gasto do mês não configurado", http.StatusServiceUnavailable)
		return
	}
	g, err := h.gasto.Atual(r.Context())
	if err != nil {
		log.Printf("gasto do mês: %v", err)
		http.Error(w, "não deu para consultar o gasto agora (veja o log da API)", http.StatusBadGateway)
		return
	}
	responderJSON(w, http.StatusOK, g)
}

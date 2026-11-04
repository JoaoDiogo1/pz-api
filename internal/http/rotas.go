package http

import (
	"net/http"

	"github.com/JoaoDiogo1/pz-api/internal/origem"
	"github.com/JoaoDiogo1/pz-api/internal/web"
)

func (h *Handlers) Rotas() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.Logout)
	mux.HandleFunc("GET /saude", h.Saude)
	mux.HandleFunc("GET /status", h.RequerAutenticacao(h.Status))
	mux.HandleFunc("GET /me", h.RequerAutenticacao(h.Me))
	mux.HandleFunc("GET /jogadores", h.RequerAutenticacao(h.Jogadores))
	mux.HandleFunc("GET /estatisticas", h.RequerAutenticacao(h.Estatisticas))
	mux.HandleFunc("GET /maquina", h.RequerAutenticacao(h.SaudeDaMaquina))
	mux.HandleFunc("GET /mundo", h.RequerAutenticacao(h.Mundo))
	mux.HandleFunc("GET /ranking", h.RequerAutenticacao(h.Ranking))
	mux.HandleFunc("GET /temporadas", h.RequerAutenticacao(h.ListarTemporadas))
	mux.HandleFunc("GET /personagem", h.RequerAutenticacao(h.Personagem))
	mux.HandleFunc("GET /tags", h.RequerAutenticacao(h.Tags))
	mux.HandleFunc("POST /servidor/tag", h.RequerAutenticacao(h.EscolherTag)) // o dono ou o admin (tags.go)

	mux.HandleFunc("POST /servidor/ligar", h.RequerAdmin(h.LigarServidor))
	mux.HandleFunc("POST /servidor/desligar", h.RequerAdmin(h.DesligarServidor))
	mux.HandleFunc("POST /servidor/temporada", h.RequerAdmin(h.NovaTemporada))
	mux.HandleFunc("POST /servidor/condecorar", h.RequerAdmin(h.Condecorar))
	mux.HandleFunc("POST /servidor/condecorar/retirar", h.RequerAdmin(h.RetirarCondecoracao))
	mux.HandleFunc("POST /servidor/visual", h.RequerAdmin(h.SalvarVisual))
	mux.HandleFunc("POST /servidor/visual/limpar", h.RequerAdmin(h.LimparVisual))
	mux.HandleFunc("GET /jobs/{id}", h.RequerAdmin(h.ConsultarJob))

	mux.HandleFunc("GET /admin/diagnostico", h.RequerAdmin(h.ListarDiagnosticos))
	mux.HandleFunc("GET /admin/diagnostico/{id}", h.RequerAdmin(h.RodarDiagnostico))
	mux.HandleFunc("GET /admin/log-jogo", h.RequerAdmin(h.LogDoJogo))
	mux.HandleFunc("GET /admin/eventos", h.RequerAdmin(h.ListarEventos))
	mux.HandleFunc("GET /admin/gasto", h.RequerAdmin(h.GastoDoMes))
	mux.HandleFunc("GET /admin/condecoracoes", h.RequerAdmin(h.ListarCondecoracoes))

	web.Registrar(mux)

	return origem.Exigir(h.segredoOrigem, mux)
}

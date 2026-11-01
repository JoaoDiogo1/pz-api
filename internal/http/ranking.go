package http

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// LeitorRanking monta o ranking a partir do PerkLog (pacote ranking), com os
// extras do banco (honras e pódios).
type LeitorRanking interface {
	Ler(desde time.Time, extras ranking.Extras) (ranking.Ranking, error)
}

// Temporadas guarda as temporadas do ranking (pacote store).
type Temporadas interface {
	TemporadaAtual(ctx context.Context) (*store.Temporada, error)
	ListarTemporadas(ctx context.Context) ([]store.Temporada, error)
	AbrirTemporada(ctx context.Context, nome string, inicio, agora time.Time, fotoDaAnterior string) error
}

// Honras guarda as medalhas de honra (pacote store).
type Honras interface {
	InserirHonra(ctx context.Context, h store.Honra) error
	ListarHonras(ctx context.Context, desde time.Time) ([]store.Honra, error)
}

// ComRanking liga GET /ranking, GET /temporadas e POST /servidor/temporada.
// Se t também guardar honras (o store guarda), liga POST /servidor/honra.
func ComRanking(l LeitorRanking, t Temporadas) Opcao {
	return func(h *Handlers) {
		h.ranking, h.temporadas = l, t
		if hs, ok := t.(Honras); ok {
			h.honras = hs
		}
	}
}

// podiosNaFoto: quantos nomes do ranking final entram no Hall da fama.
const podiosNaFoto = 3

// extras junta o que o ranking precisa do banco: as honras a partir de
// desde e os pódios das temporadas encerradas (da foto final de cada uma).
func (h *Handlers) extras(ctx context.Context, desde time.Time) (ranking.Extras, error) {
	var e ranking.Extras
	if h.honras != nil {
		lista, err := h.honras.ListarHonras(ctx, desde)
		if err != nil {
			return e, err
		}
		for _, x := range lista {
			e.Honras = append(e.Honras, ranking.Honra{Jogador: x.Jogador, Motivo: x.Motivo, Por: x.Por, Quando: x.Quando})
		}
	}
	if h.temporadas != nil {
		lista, err := h.temporadas.ListarTemporadas(ctx)
		if err != nil {
			return e, err
		}
		for _, t := range lista {
			if t.Fim == nil || t.Foto == "" {
				continue
			}
			var foto struct {
				Jogadores []struct {
					Nome string `json:"nome"`
				} `json:"jogadores"`
			}
			if json.Unmarshal([]byte(t.Foto), &foto) != nil || len(foto.Jogadores) == 0 {
				continue
			}
			p := ranking.Podio{Temporada: t.Nome, Fim: *t.Fim}
			for i := 0; i < len(foto.Jogadores) && i < podiosNaFoto; i++ {
				p.Jogadores = append(p.Jogadores, foto.Jogadores[i].Nome)
			}
			e.Podios = append(e.Podios, p)
		}
	}
	return e, nil
}

type temporadaResposta struct {
	ID     int64           `json:"id"`
	Nome   string          `json:"nome"`
	Inicio time.Time       `json:"inicio"`
	Fim    *time.Time      `json:"fim,omitempty"`
	Foto   json.RawMessage `json:"foto,omitempty"` // ranking final (só nas encerradas)
}

func paraResposta(t store.Temporada) temporadaResposta {
	r := temporadaResposta{ID: t.ID, Nome: t.Nome, Inicio: t.Inicio, Fim: t.Fim}
	if t.Foto != "" && json.Valid([]byte(t.Foto)) {
		r.Foto = json.RawMessage(t.Foto)
	}
	return r
}

func (h *Handlers) temporadaAtual(ctx context.Context) (*store.Temporada, error) {
	if h.temporadas == nil {
		return nil, nil
	}
	return h.temporadas.TemporadaAtual(ctx)
}

// Ranking responde o ranking da temporada atual (ou de todo o log, sem temporada).
func (h *Handlers) Ranking(w http.ResponseWriter, r *http.Request) {
	if h.ranking == nil {
		http.Error(w, "ranking não configurado", http.StatusServiceUnavailable)
		return
	}
	atual, err := h.temporadaAtual(r.Context())
	if err != nil {
		log.Printf("temporada atual: %v", err)
		http.Error(w, "não deu para ler a temporada", http.StatusInternalServerError)
		return
	}
	var desde time.Time
	var temporada *temporadaResposta
	if atual != nil {
		desde = atual.Inicio
		t := paraResposta(*atual)
		temporada = &t
	}
	extras, err := h.extras(r.Context(), desde)
	if err != nil {
		log.Printf("extras do ranking: %v", err)
		http.Error(w, "não deu para ler as medalhas do banco", http.StatusInternalServerError)
		return
	}
	rk, err := h.ranking.Ler(desde, extras)
	if err != nil {
		log.Printf("ranking: %v", err)
		http.Error(w, "não deu para montar o ranking", http.StatusInternalServerError)
		return
	}
	// "eu": o jogador do ranking com o mesmo nome do usuário logado, sem
	// diferenciar maiúsculas (no painel é "Sly", no jogo pode ser "sly").
	eu := ""
	if u, ok := r.Context().Value(chaveUsuario).(*store.Usuario); ok {
		for _, j := range rk.Jogadores {
			if strings.EqualFold(j.Nome, u.Username) {
				eu = j.Nome
				break
			}
		}
	}
	responderJSON(w, http.StatusOK, struct {
		Temporada *temporadaResposta `json:"temporada"`
		Eu        string             `json:"eu,omitempty"`
		ranking.Ranking
	}{temporada, eu, rk})
}

// ListarTemporadas responde todas as temporadas, a atual primeiro.
func (h *Handlers) ListarTemporadas(w http.ResponseWriter, r *http.Request) {
	if h.temporadas == nil {
		http.Error(w, "temporadas não configuradas", http.StatusServiceUnavailable)
		return
	}
	lista, err := h.temporadas.ListarTemporadas(r.Context())
	if err != nil {
		log.Printf("listar temporadas: %v", err)
		http.Error(w, "não deu para listar as temporadas", http.StatusInternalServerError)
		return
	}
	saida := make([]temporadaResposta, 0, len(lista))
	for _, t := range lista {
		saida = append(saida, paraResposta(t))
	}
	responderJSON(w, http.StatusOK, saida)
}

const maxNomeTemporada = 60

// NovaTemporada (só admin) encerra a temporada atual guardando a foto final
// do ranking e abre outra. Fica em /servidor/ porque é o caminho em que o
// CloudFront deixa passar POST para a API.
func (h *Handlers) NovaTemporada(w http.ResponseWriter, r *http.Request) {
	if h.temporadas == nil || h.ranking == nil {
		http.Error(w, "temporadas não configuradas", http.StatusServiceUnavailable)
		return
	}
	var pedido struct {
		Nome   string `json:"nome"`
		Inicio string `json:"inicio"` // "2026-10-16" (opcional; vazio = agora)
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "corpo inválido: envie {\"nome\": \"...\", \"inicio\": \"AAAA-MM-DD\"}", http.StatusBadRequest)
		return
	}
	nome := strings.TrimSpace(pedido.Nome)
	if nome == "" || utf8.RuneCountInString(nome) > maxNomeTemporada {
		http.Error(w, "o nome da temporada precisa ter de 1 a 60 caracteres", http.StatusBadRequest)
		return
	}
	agora := time.Now().UTC()
	inicio := agora
	if pedido.Inicio != "" {
		dia, err := time.Parse(time.DateOnly, pedido.Inicio)
		if err != nil || dia.After(agora) {
			http.Error(w, "início inválido: use AAAA-MM-DD, sem data no futuro", http.StatusBadRequest)
			return
		}
		inicio = dia
	}

	atual, err := h.temporadas.TemporadaAtual(r.Context())
	if err != nil {
		log.Printf("temporada atual: %v", err)
		http.Error(w, "não deu para ler a temporada", http.StatusInternalServerError)
		return
	}
	foto := ""
	if atual != nil {
		extras, err := h.extras(r.Context(), atual.Inicio)
		if err != nil {
			log.Printf("extras para a foto da temporada: %v", err)
			http.Error(w, "não deu para guardar o ranking final; nada foi alterado", http.StatusInternalServerError)
			return
		}
		rk, err := h.ranking.Ler(atual.Inicio, extras)
		if err != nil {
			log.Printf("ranking para a foto da temporada: %v", err)
			http.Error(w, "não deu para guardar o ranking final; nada foi alterado", http.StatusInternalServerError)
			return
		}
		dados, _ := json.Marshal(rk)
		foto = string(dados)
	}
	if err := h.temporadas.AbrirTemporada(r.Context(), nome, inicio, agora, foto); err != nil {
		log.Printf("abrir temporada: %v", err)
		http.Error(w, "não deu para abrir a temporada", http.StatusInternalServerError)
		return
	}
	detalhe := "abriu \"" + nome + "\""
	if atual != nil {
		detalhe = "encerrou \"" + atual.Nome + "\" e " + detalhe
	}
	h.anotar(r, eventos.TipoTemporada, detalhe)
	responderJSON(w, http.StatusCreated, map[string]string{"mensagem": "temporada aberta"})
}

const (
	maxNomeJogadorHonra = 40
	maxMotivoHonra      = 120
)

// NovaHonra (só admin) dá uma medalha de honra a um jogador, com o motivo.
// Vale 50 pontos no ranking e aparece na linha do tempo.
func (h *Handlers) NovaHonra(w http.ResponseWriter, r *http.Request) {
	if h.honras == nil {
		http.Error(w, "medalhas de honra não configuradas", http.StatusServiceUnavailable)
		return
	}
	var pedido struct {
		Jogador string `json:"jogador"`
		Motivo  string `json:"motivo"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "corpo inválido: envie {\"jogador\": \"...\", \"motivo\": \"...\"}", http.StatusBadRequest)
		return
	}
	jogador, motivo := strings.TrimSpace(pedido.Jogador), strings.TrimSpace(pedido.Motivo)
	if jogador == "" || utf8.RuneCountInString(jogador) > maxNomeJogadorHonra {
		http.Error(w, "o nome do jogador precisa ter de 1 a 40 caracteres", http.StatusBadRequest)
		return
	}
	if motivo == "" || utf8.RuneCountInString(motivo) > maxMotivoHonra {
		http.Error(w, "o motivo precisa ter de 1 a 120 caracteres", http.StatusBadRequest)
		return
	}
	por := "admin"
	if u, ok := r.Context().Value(chaveUsuario).(*store.Usuario); ok {
		por = u.Username
	}
	honra := store.Honra{Jogador: jogador, Motivo: motivo, Por: por, Quando: time.Now().UTC()}
	if err := h.honras.InserirHonra(r.Context(), honra); err != nil {
		log.Printf("inserir honra: %v", err)
		http.Error(w, "não deu para guardar a medalha", http.StatusInternalServerError)
		return
	}
	h.anotar(r, eventos.TipoHonra, "medalha de honra para "+jogador+": "+motivo)
	responderJSON(w, http.StatusCreated, map[string]string{"mensagem": "medalha de honra dada"})
}

package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	"github.com/JoaoDiogo1/pz-api/internal/ponte"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// TagsJogo guarda a tag que cada jogador mostra em cima do personagem no
// jogo (pacote store). Sem escolha = automática.
type TagsJogo interface {
	SalvarTagJogo(ctx context.Context, jogador, tag, por string, quando time.Time) error
	ListarTagsJogo(ctx context.Context) (map[string]string, error)
}

// rankingDaTemporada monta o ranking da temporada atual, com os extras.
func (h *Handlers) rankingDaTemporada(ctx context.Context) (ranking.Ranking, error) {
	var desde time.Time
	atual, err := h.temporadaAtual(ctx)
	if err != nil {
		return ranking.Ranking{}, err
	}
	if atual != nil {
		desde = atual.Inicio
	}
	extras, err := h.extras(ctx)
	if err != nil {
		return ranking.Ranking{}, err
	}
	return h.ranking.Ler(desde, extras)
}

var errSemPermissaoTag = errors.New("só o próprio jogador ou o admin escolhe esta tag")

// jogadorDaTag acha o jogador no ranking (vazio = o próprio usuário) e
// confere a permissão: cada um mexe na sua; o admin, em qualquer uma.
func jogadorDaTag(rk ranking.Ranking, u *store.Usuario, nome string) (ranking.Jogador, error) {
	if nome == "" {
		nome = u.Username
	}
	for _, j := range rk.Jogadores {
		if strings.EqualFold(j.Nome, nome) {
			if !strings.EqualFold(j.Nome, u.Username) && !u.Admin {
				return ranking.Jogador{}, errSemPermissaoTag
			}
			return j, nil
		}
	}
	return ranking.Jogador{}, errNaoEncontrado
}

var errNaoEncontrado = errors.New("jogador não encontrado no ranking desta temporada")

func (h *Handlers) semTags(w http.ResponseWriter) bool {
	if h.ranking == nil || h.tagsJogo == nil {
		http.Error(w, "tags do jogo não configuradas", http.StatusServiceUnavailable)
		return true
	}
	return false
}

type respostaTags struct {
	Jogador   string             `json:"jogador"`
	Escolha   string             `json:"escolha"`             // "auto", "nenhuma" ou o id de uma opção
	Mostrando *ranking.OpcaoTag  `json:"mostrando,omitempty"` // o que aparece no jogo agora (nil = sem tag)
	Opcoes    []ranking.OpcaoTag `json:"opcoes"`
}

// Tags responde as tags que o jogador pode mostrar no jogo e a escolhida.
// ?jogador= é para o admin ver a de outro.
func (h *Handlers) Tags(w http.ResponseWriter, r *http.Request) {
	if h.semTags(w) {
		return
	}
	u, ok := r.Context().Value(chaveUsuario).(*store.Usuario)
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}
	rk, err := h.rankingDaTemporada(r.Context())
	if err != nil {
		log.Printf("ranking para as tags: %v", err)
		http.Error(w, "não deu para montar o ranking", http.StatusInternalServerError)
		return
	}
	j, err := jogadorDaTag(rk, u, strings.TrimSpace(r.URL.Query().Get("jogador")))
	if err != nil {
		h.erroDaTag(w, err)
		return
	}
	escolhas, err := h.tagsJogo.ListarTagsJogo(r.Context())
	if err != nil {
		log.Printf("listar tags do jogo: %v", err)
		http.Error(w, "não deu para ler as tags", http.StatusInternalServerError)
		return
	}
	escolha := escolhas[strings.ToLower(j.Nome)]
	if escolha == "" {
		escolha = ranking.TagAutomatica
	}
	resposta := respostaTags{Jogador: j.Nome, Escolha: escolha, Opcoes: ranking.OpcoesDeTag(j)}
	if tag, ok := ranking.TagDoJogador(j, escolha); ok {
		resposta.Mostrando = &tag
	}
	responderJSON(w, http.StatusOK, resposta)
}

// EscolherTag grava a tag que o jogador mostra no jogo. Cada um escolhe a
// sua, entre as que já conquistou; o admin escolhe a de qualquer um. Fica em
// /servidor/ porque é o caminho em que o CloudFront deixa passar POST.
func (h *Handlers) EscolherTag(w http.ResponseWriter, r *http.Request) {
	if h.semTags(w) {
		return
	}
	u, ok := r.Context().Value(chaveUsuario).(*store.Usuario)
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}
	var pedido struct {
		Jogador string `json:"jogador"`
		Tag     string `json:"tag"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, `corpo inválido: envie {"jogador": "...", "tag": "auto"}`, http.StatusBadRequest)
		return
	}
	rk, err := h.rankingDaTemporada(r.Context())
	if err != nil {
		log.Printf("ranking para escolher a tag: %v", err)
		http.Error(w, "não deu para montar o ranking", http.StatusInternalServerError)
		return
	}
	j, err := jogadorDaTag(rk, u, strings.TrimSpace(pedido.Jogador))
	if err != nil {
		h.erroDaTag(w, err)
		return
	}
	tag := strings.TrimSpace(pedido.Tag)
	if tag == "" {
		tag = ranking.TagAutomatica
	}
	if !ranking.TagValida(j, tag) {
		http.Error(w, "essa tag não está entre as que o jogador conquistou", http.StatusBadRequest)
		return
	}
	if err := h.tagsJogo.SalvarTagJogo(r.Context(), j.Nome, tag, u.Username, time.Now().UTC()); err != nil {
		log.Printf("salvar tag do jogo: %v", err)
		http.Error(w, "não deu para salvar a tag", http.StatusInternalServerError)
		return
	}
	h.anotar(r, eventos.TipoVisual, "trocou a tag no jogo de "+j.Nome+" para "+tag)
	responderJSON(w, http.StatusOK, map[string]string{"mensagem": "tag salva; aparece no jogo em até 1 minuto"})
}

func (h *Handlers) erroDaTag(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errSemPermissaoTag):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, errNaoEncontrado):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, "erro ao achar o jogador", http.StatusInternalServerError)
	}
}

// ExportarParaOJogo grava, a cada intervalo, o arquivo que o mod lê
// (ponte.ArquivoPainel): a tag de cada jogador e as medalhas novas. Para
// quando ctx acaba. Erros vão para o log no máximo a cada 10 min (sem
// permissão na pasta, por exemplo); o resto da API segue normal.
func (h *Handlers) ExportarParaOJogo(ctx context.Context, pasta string, intervalo time.Duration) {
	if h.ranking == nil {
		log.Println("arquivo do mod: ranking não configurado, nada a gravar")
		return
	}
	painel := ponte.NewPainel()
	var ultimoErro time.Time
	rodar := func() {
		rk, err := h.rankingDaTemporada(ctx)
		escolhas := map[string]string{}
		if err == nil && h.tagsJogo != nil {
			escolhas, err = h.tagsJogo.ListarTagsJogo(ctx)
		}
		if err == nil {
			err = ponte.GravarPainel(pasta, painel.Montar(rk, escolhas, time.Now().UTC()))
		}
		if err != nil && ctx.Err() == nil && time.Since(ultimoErro) > 10*time.Minute {
			ultimoErro = time.Now()
			log.Printf("arquivo do mod (tags e avisos): %v", err)
		}
	}
	rodar()
	t := time.NewTicker(intervalo)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			rodar()
		}
	}
}

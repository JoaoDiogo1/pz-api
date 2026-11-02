package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

// Condecoracoes guarda as medalhas dadas pelo admin e o visual dos nomes
// (pacote store).
type Condecoracoes interface {
	InserirCondecoracao(ctx context.Context, c store.Condecoracao) (int64, error)
	BuscarCondecoracao(ctx context.Context, id int64) (store.Condecoracao, error)
	RemoverCondecoracao(ctx context.Context, id int64) error
	ListarCondecoracoes(ctx context.Context, desde time.Time) ([]store.Condecoracao, error)
	SalvarVisual(ctx context.Context, v store.Visual) error
	RemoverVisual(ctx context.Context, jogador string) error
	ListarVisuais(ctx context.Context) ([]store.Visual, error)
}

const (
	maxNomeJogador = 40
	maxMotivo      = 120
	maxTitulo      = 30
	maxNivelTrilha = 4
)

// quem devolve o username do admin logado.
func quem(r *http.Request) string {
	if u, ok := r.Context().Value(chaveUsuario).(*store.Usuario); ok {
		return u.Username
	}
	return "admin"
}

func nomeDoJogador(nome string) (string, bool) {
	nome = strings.TrimSpace(nome)
	return nome, nome != "" && utf8.RuneCountInString(nome) <= maxNomeJogador
}

func (h *Handlers) semCondecoracoes(w http.ResponseWriter) bool {
	if h.condecoracoes == nil {
		http.Error(w, "condecorações não configuradas", http.StatusServiceUnavailable)
		return true
	}
	return false
}

// Condecorar (só admin) dá qualquer medalha do catálogo a um jogador. Pode
// repetir: cada vez conta de novo. Trilhas pedem o nível (1 bronze ... 4
// diamante); lendárias pedem motivo.
func (h *Handlers) Condecorar(w http.ResponseWriter, r *http.Request) {
	if h.semCondecoracoes(w) {
		return
	}
	var pedido struct {
		Jogador string `json:"jogador"`
		Medalha string `json:"medalha"`
		Nivel   int    `json:"nivel"`
		Motivo  string `json:"motivo"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, `corpo inválido: envie {"jogador": "...", "medalha": "heroico:heroi", "nivel": 0, "motivo": "..."}`, http.StatusBadRequest)
		return
	}
	jogador, ok := nomeDoJogador(pedido.Jogador)
	if !ok {
		http.Error(w, "o nome do jogador precisa ter de 1 a 40 caracteres", http.StatusBadRequest)
		return
	}
	item, ok := ranking.BuscarNoCatalogo(pedido.Medalha)
	if !ok {
		http.Error(w, "medalha desconhecida", http.StatusBadRequest)
		return
	}
	nivel := 0
	if item.Niveis {
		if pedido.Nivel < 1 || pedido.Nivel > maxNivelTrilha {
			http.Error(w, "escolha o nível da trilha: 1 (bronze) a 4 (diamante)", http.StatusBadRequest)
			return
		}
		nivel = pedido.Nivel
	}
	motivo := strings.TrimSpace(pedido.Motivo)
	if utf8.RuneCountInString(motivo) > maxMotivo {
		http.Error(w, "o motivo pode ter até 120 caracteres", http.StatusBadRequest)
		return
	}
	if item.Motivo && motivo == "" {
		http.Error(w, "esta condecoração é lendária: escreva o motivo", http.StatusBadRequest)
		return
	}
	c := store.Condecoracao{Jogador: jogador, Medalha: item.ID, Nivel: nivel, Motivo: motivo, Por: quem(r), Quando: time.Now().UTC()}
	id, err := h.condecoracoes.InserirCondecoracao(r.Context(), c)
	if err != nil {
		log.Printf("inserir condecoração: %v", err)
		http.Error(w, "não deu para guardar a medalha", http.StatusInternalServerError)
		return
	}
	h.anotar(r, eventos.TipoCondecoracao, descreverCondecoracao(item, c, "para"))
	responderJSON(w, http.StatusCreated, map[string]any{"mensagem": "medalha dada", "id": id})
}

func descreverCondecoracao(item ranking.ItemCatalogo, c store.Condecoracao, preposicao string) string {
	nome := item.Icone + " " + item.Nome
	if item.Niveis && c.Nivel > 0 {
		nome += fmt.Sprintf(" (nível %d)", c.Nivel)
	}
	texto := nome + " " + preposicao + " " + c.Jogador
	if c.Motivo != "" {
		texto += ": " + c.Motivo
	}
	return texto
}

// RetirarCondecoracao (só admin) tira uma medalha dada por engano.
func (h *Handlers) RetirarCondecoracao(w http.ResponseWriter, r *http.Request) {
	if h.semCondecoracoes(w) {
		return
	}
	var pedido struct {
		ID int64 `json:"id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil || pedido.ID <= 0 {
		http.Error(w, `corpo inválido: envie {"id": 123}`, http.StatusBadRequest)
		return
	}
	c, err := h.condecoracoes.BuscarCondecoracao(r.Context(), pedido.ID)
	if err == nil {
		err = h.condecoracoes.RemoverCondecoracao(r.Context(), pedido.ID)
	}
	if errors.Is(err, store.ErrNaoEncontrado) {
		http.Error(w, "essa medalha não existe (já foi retirada?)", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("retirar condecoração: %v", err)
		http.Error(w, "não deu para retirar a medalha", http.StatusInternalServerError)
		return
	}
	item, ok := ranking.BuscarNoCatalogo(c.Medalha)
	if !ok {
		item = ranking.ItemCatalogo{Nome: c.Medalha}
	}
	c.Motivo = ""
	h.anotar(r, eventos.TipoCondecoracao, "retirou "+descreverCondecoracao(item, c, "de"))
	responderJSON(w, http.StatusOK, map[string]string{"mensagem": "medalha retirada"})
}

// SalvarVisual (só admin) personaliza o nome de um jogador: cor, efeito, até
// 3 emojis e título. Campo vazio = automático (segue as condecorações).
func (h *Handlers) SalvarVisual(w http.ResponseWriter, r *http.Request) {
	if h.semCondecoracoes(w) {
		return
	}
	var pedido struct {
		Jogador string   `json:"jogador"`
		Cor     string   `json:"cor"`
		Efeito  string   `json:"efeito"`
		Emojis  []string `json:"emojis"`
		Titulo  string   `json:"titulo"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, `corpo inválido: envie {"jogador": "...", "cor": "", "efeito": "", "emojis": [], "titulo": ""}`, http.StatusBadRequest)
		return
	}
	jogador, ok := nomeDoJogador(pedido.Jogador)
	if !ok {
		http.Error(w, "o nome do jogador precisa ter de 1 a 40 caracteres", http.StatusBadRequest)
		return
	}
	if !ranking.CorValida(pedido.Cor) {
		http.Error(w, "cor inválida: use uma de "+strings.Join(ranking.CoresPermitidas, ", "), http.StatusBadRequest)
		return
	}
	if !ranking.EfeitoValido(pedido.Efeito) {
		http.Error(w, "efeito inválido: use um de "+strings.Join(ranking.EfeitosPermitidos, ", "), http.StatusBadRequest)
		return
	}
	if len(pedido.Emojis) > ranking.MaxEmojis {
		http.Error(w, "escolha até 3 emojis", http.StatusBadRequest)
		return
	}
	emojis := []string{}
	for _, e := range pedido.Emojis {
		if !ranking.EmojiValido(e) {
			http.Error(w, "emoji fora da lista do painel", http.StatusBadRequest)
			return
		}
		if !contemString(emojis, e) {
			emojis = append(emojis, e)
		}
	}
	titulo := strings.Join(strings.Fields(pedido.Titulo), " ")
	if utf8.RuneCountInString(titulo) > maxTitulo {
		http.Error(w, "o título pode ter até 30 caracteres", http.StatusBadRequest)
		return
	}
	v := store.Visual{Jogador: jogador, Cor: pedido.Cor, Efeito: pedido.Efeito, Emojis: emojis, Titulo: titulo, Por: quem(r), Quando: time.Now().UTC()}
	var err error
	if v.Cor == "" && v.Efeito == "" && len(v.Emojis) == 0 && v.Titulo == "" {
		err = h.condecoracoes.RemoverVisual(r.Context(), jogador)
	} else {
		err = h.condecoracoes.SalvarVisual(r.Context(), v)
	}
	if err != nil {
		log.Printf("salvar visual: %v", err)
		http.Error(w, "não deu para salvar o visual", http.StatusInternalServerError)
		return
	}
	h.anotar(r, eventos.TipoVisual, "personalizou o nome de "+jogador)
	responderJSON(w, http.StatusOK, map[string]string{"mensagem": "visual salvo"})
}

// LimparVisual (só admin) volta o nome do jogador ao automático.
func (h *Handlers) LimparVisual(w http.ResponseWriter, r *http.Request) {
	if h.semCondecoracoes(w) {
		return
	}
	var pedido struct {
		Jogador string `json:"jogador"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, `corpo inválido: envie {"jogador": "..."}`, http.StatusBadRequest)
		return
	}
	jogador, ok := nomeDoJogador(pedido.Jogador)
	if !ok {
		http.Error(w, "o nome do jogador precisa ter de 1 a 40 caracteres", http.StatusBadRequest)
		return
	}
	if err := h.condecoracoes.RemoverVisual(r.Context(), jogador); err != nil {
		log.Printf("limpar visual: %v", err)
		http.Error(w, "não deu para limpar o visual", http.StatusInternalServerError)
		return
	}
	h.anotar(r, eventos.TipoVisual, "voltou o nome de "+jogador+" ao automático")
	responderJSON(w, http.StatusOK, map[string]string{"mensagem": "visual automático"})
}

type concedidaResposta struct {
	ranking.Concedida
	Nome     string `json:"nome"`
	Icone    string `json:"icone"`
	Grupo    string `json:"grupo"`
	Raridade string `json:"raridade,omitempty"`
}

type visualResposta struct {
	Jogador string `json:"jogador"`
	ranking.Visual
	Por    string    `json:"por"`
	Quando time.Time `json:"quando"`
}

// ListarCondecoracoes (só admin) mostra as medalhas dadas na temporada atual
// (a mais recente primeiro, para poder retirar) e os nomes personalizados.
func (h *Handlers) ListarCondecoracoes(w http.ResponseWriter, r *http.Request) {
	if h.semCondecoracoes(w) {
		return
	}
	atual, err := h.temporadaAtual(r.Context())
	if err != nil {
		log.Printf("temporada atual: %v", err)
		http.Error(w, "não deu para ler a temporada", http.StatusInternalServerError)
		return
	}
	var desde time.Time
	if atual != nil {
		desde = atual.Inicio
	}
	lista, err := h.condecoracoes.ListarCondecoracoes(r.Context(), desde)
	if err != nil {
		log.Printf("listar condecorações: %v", err)
		http.Error(w, "não deu para listar as medalhas", http.StatusInternalServerError)
		return
	}
	visuais, err := h.condecoracoes.ListarVisuais(r.Context())
	if err != nil {
		log.Printf("listar visuais: %v", err)
		http.Error(w, "não deu para listar os visuais", http.StatusInternalServerError)
		return
	}
	saida := struct {
		Concedidas []concedidaResposta `json:"concedidas"`
		Visuais    []visualResposta    `json:"visuais"`
		Cores      []string            `json:"cores"`
		Efeitos    []string            `json:"efeitos"`
		Emojis     []string            `json:"emojis"`
	}{[]concedidaResposta{}, []visualResposta{}, ranking.CoresPermitidas, ranking.EfeitosPermitidos, ranking.EmojisPermitidos}
	for i := len(lista) - 1; i >= 0; i-- {
		c := paraConcedida(lista[i])
		item, _ := ranking.BuscarNoCatalogo(c.Medalha)
		saida.Concedidas = append(saida.Concedidas, concedidaResposta{Concedida: c, Nome: item.Nome, Icone: item.Icone, Grupo: item.Grupo, Raridade: item.Raridade})
	}
	for _, v := range visuais {
		saida.Visuais = append(saida.Visuais, visualResposta{Jogador: v.Jogador,
			Visual: ranking.Visual{Cor: v.Cor, Efeito: v.Efeito, Emojis: v.Emojis, Titulo: v.Titulo}, Por: v.Por, Quando: v.Quando})
	}
	responderJSON(w, http.StatusOK, saida)
}

func contemString(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

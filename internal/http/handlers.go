package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/server"
)

const nomeCookieSessao = "pz_sessao"

type Handlers struct {
	servidor *server.Servidor
	usuarios *auth.GerenciadorUsuarios
}

func NewHandlers(s *server.Servidor, u *auth.GerenciadorUsuarios) *Handlers {
	return &Handlers{servidor: s, usuarios: u}
}

func (h *Handlers) Status(w http.ResponseWriter, r *http.Request) {
	estado, err := h.servidor.Status(r.Context())
	if err != nil {
		http.Error(w, "erro ao consultar o servidor", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "estado: %s\n", estado)
}

type requisicaoLogin struct {
	Username string `json:"username"`
	Senha    string `json:"senha"`
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req requisicaoLogin
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo da requisição inválido", http.StatusBadRequest)
		return
	}

	sessaoID, err := h.usuarios.Login(r.Context(), req.Username, req.Senha)
	if err != nil {
		if errors.Is(err, auth.ErrCredenciaisInvalidas) {
			http.Error(w, "credenciais inválidas", http.StatusUnauthorized)
			return
		}
		http.Error(w, "erro ao fazer login", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     nomeCookieSessao,
		Value:    sessaoID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	fmt.Fprintf(w, "login bem-sucedido\n")
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(nomeCookieSessao)
	if err != nil {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	usuario, err := h.usuarios.UsuarioDaSessao(r.Context(), cookie.Value)
	if err != nil {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	fmt.Fprintf(w, "logado como: %s (admin=%v)\n", usuario.Username, usuario.Admin)
}

package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

const nomeCookieSessao = "pz_sessao"

type chaveContexto string

const chaveUsuario chaveContexto = "usuario"

type Handlers struct {
	servidor     *server.Servidor
	usuarios     *auth.GerenciadorUsuarios
	presenca     LeitorPresenca     // opcional: nil quando o RCON não está configurado
	cookieSeguro bool               // se true, o cookie de sessão só viaja por HTTPS
	estatisticas LeitorEstatisticas // opcional: nil quando não há fonte de log
}

// Opcao ajusta um Handlers na hora de criá-lo (functional options).
type Opcao func(*Handlers)

// ComCookieSeguro liga (ou não) o atributo Secure no cookie de sessão.
// Deve ficar ligado sempre que a API for servida por HTTPS.
func ComCookieSeguro(seguro bool) Opcao {
	return func(h *Handlers) { h.cookieSeguro = seguro }
}

func NewHandlers(s *server.Servidor, u *auth.GerenciadorUsuarios, opcoes ...Opcao) *Handlers {
	h := &Handlers{servidor: s, usuarios: u}
	for _, aplicar := range opcoes {
		aplicar(h)
	}
	return h
}

type respostaStatus struct {
	Estado string `json:"estado"`
}

func (h *Handlers) Status(w http.ResponseWriter, r *http.Request) {
	estado, err := h.servidor.Status(r.Context())
	if err != nil {
		http.Error(w, "erro ao consultar o servidor", http.StatusInternalServerError)
		return
	}

	responderJSON(w, http.StatusOK, respostaStatus{Estado: string(estado)})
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
		Secure:   h.cookieSeguro,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	fmt.Fprintf(w, "login bem-sucedido\n")
}

type respostaMe struct {
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	usuario, ok := r.Context().Value(chaveUsuario).(*store.Usuario)
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	resposta := respostaMe{Username: usuario.Username, Admin: usuario.Admin}
	if err := json.NewEncoder(w).Encode(resposta); err != nil {
		log.Printf("erro ao escrever resposta de /me: %v", err)
	}
}

// Logout encerra a sessão do cookie (se houver) e manda o navegador apagá-lo.
// Responde 204 mesmo sem sessão válida: sair de onde já se saiu não é erro.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(nomeCookieSessao); err == nil {
		err := h.usuarios.Logout(r.Context(), cookie.Value)
		if err != nil && !errors.Is(err, store.ErrSessaoInvalida) {
			log.Printf("erro ao encerrar sessão: %v", err)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     nomeCookieSessao,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSeguro,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) RequerAutenticacao(proximo http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		ctx := context.WithValue(r.Context(), chaveUsuario, usuario)
		proximo(w, r.WithContext(ctx))
	}
}

func (h *Handlers) RequerAdmin(proximo http.HandlerFunc) http.HandlerFunc {
	return h.RequerAutenticacao(func(w http.ResponseWriter, r *http.Request) {
		usuario, ok := r.Context().Value(chaveUsuario).(*store.Usuario)
		if !ok || !usuario.Admin {
			http.Error(w, "acesso negado", http.StatusForbidden)
			return
		}

		proximo(w, r)
	})
}

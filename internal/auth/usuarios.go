package auth

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/JoaoDiogo1/pz-api/internal/store"
)

var ErrCredenciaisInvalidas = errors.New("credenciais inválidas")

type GerenciadorUsuarios struct {
	store *store.Store
}

func NewGerenciadorUsuarios(s *store.Store) *GerenciadorUsuarios {
	return &GerenciadorUsuarios{store: s}
}

func (g *GerenciadorUsuarios) CriarUsuario(ctx context.Context, username, senha string, admin bool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("gerar hash da senha: %w", err)
	}

	if err := g.store.CriarUsuario(ctx, username, string(hash), admin); err != nil {
		return fmt.Errorf("criar usuário: %w", err)
	}

	return nil
}

func (g *GerenciadorUsuarios) Autenticar(ctx context.Context, username, senha string) (*store.Usuario, error) {
	usuario, err := g.store.BuscarPorUsername(ctx, username)
	if err != nil {
		if errors.Is(err, store.ErrUsuarioNaoEncontrado) {
			return nil, ErrCredenciaisInvalidas
		}
		return nil, fmt.Errorf("buscar usuario: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.SenhaHash), []byte(senha)); err != nil {
		return nil, ErrCredenciaisInvalidas
	}

	return usuario, nil
}

func (g *GerenciadorUsuarios) RemoverUsuario(ctx context.Context, username string) error {
	if err := g.store.RemoverUsuario(ctx, username); err != nil {
		return fmt.Errorf("remover usuário: %w", err)
	}

	return nil
}

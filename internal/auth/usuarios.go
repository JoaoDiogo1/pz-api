package auth

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/JoaoDiogo1/pz-api/internal/store"
)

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

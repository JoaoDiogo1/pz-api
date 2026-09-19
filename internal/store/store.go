package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var ErrUsuarioNaoEncontrado = errors.New("usuário não encontrado")

type Usuario struct {
	ID        int64
	Username  string
	SenhaHash string
	Admin     bool
}

type Store struct {
	db *sql.DB
}

func Open(caminho string) (*Store, error) {
	db, err := sql.Open("sqlite", caminho)
	if err != nil {
		return nil, fmt.Errorf("abrir banco: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CriarTabelas(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS usuarios (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			username   TEXT NOT NULL UNIQUE,
			senha_hash TEXT NOT NULL,
			admin      INTEGER NOT NULL DEFAULT 0,
			criado_em  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela usuarios: %w", err)
	}

	return nil
}

func (s *Store) CriarUsuario(ctx context.Context, username, senhaHash string, admin bool) error {
	adminInt := 0
	if admin {
		adminInt = 1
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO usuarios (username, senha_hash, admin) VALUES (?, ?, ?)`,
		username, senhaHash, adminInt,
	)
	if err != nil {
		return fmt.Errorf("inserir usuario: %w", err)
	}

	return nil
}

func (s *Store) BuscarPorUsername(ctx context.Context, username string) (*Usuario, error) {
	var u Usuario
	var adminInt int

	row := s.db.QueryRowContext(ctx,
		`SELECT id, username, senha_hash, admin FROM usuarios WHERE username = ?`,
		username,
	)

	if err := row.Scan(&u.ID, &u.Username, &u.SenhaHash, &adminInt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUsuarioNaoEncontrado
		}
		return nil, fmt.Errorf("buscar usuario: %w", err)
	}

	u.Admin = adminInt == 1

	return &u, nil
}

func (s *Store) RemoverUsuario(ctx context.Context, username string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM usuarios WHERE username = ?`, username)
	if err != nil {
		return fmt.Errorf("remover usuario: %w", err)
	}

	linhas, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar remoção: %w", err)
	}

	if linhas == 0 {
		return ErrUsuarioNaoEncontrado
	}

	return nil
}

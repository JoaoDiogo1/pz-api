package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/JoaoDiogo1/pz-api/internal/eventos"
)

// maxEventos: o histórico guarda só os mais recentes (o banco não cresce sem fim).
const maxEventos = 500

var (
	ErrUsuarioNaoEncontrado = errors.New("usuário não encontrado")
	ErrSessaoInvalida       = errors.New("sessão inválida ou expirada")
)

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

	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS sessoes (
			id         TEXT PRIMARY KEY,
			usuario_id INTEGER NOT NULL,
			expira_em  DATETIME NOT NULL,
			criado_em  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (usuario_id) REFERENCES usuarios(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela sessoes: %w", err)
	}

	// Histórico de eventos. O horário fica em milissegundos (UTC) para não
	// depender de como cada driver do SQLite converte datas.
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS eventos (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			quando_ms INTEGER NOT NULL,
			quem      TEXT NOT NULL,
			tipo      TEXT NOT NULL,
			detalhe   TEXT NOT NULL DEFAULT ''
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela eventos: %w", err)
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

func (s *Store) CriarSessao(ctx context.Context, id string, usuarioID int64, expiraEm time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessoes (id, usuario_id, expira_em) VALUES (?, ?, ?)`,
		id, usuarioID, expiraEm,
	)
	if err != nil {
		return fmt.Errorf("criar sessao: %w", err)
	}

	return nil
}

func (s *Store) BuscarUsuarioPorSessao(ctx context.Context, sessaoID string) (*Usuario, error) {
	var u Usuario
	var adminInt int
	var expiraEm time.Time

	row := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.senha_hash, u.admin, s.expira_em
		FROM sessoes s
		JOIN usuarios u ON u.id = s.usuario_id
		WHERE s.id = ?
	`, sessaoID)

	if err := row.Scan(&u.ID, &u.Username, &u.SenhaHash, &adminInt, &expiraEm); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessaoInvalida
		}
		return nil, fmt.Errorf("buscar sessao: %w", err)
	}

	if time.Now().After(expiraEm) {
		return nil, ErrSessaoInvalida
	}

	u.Admin = adminInt == 1

	return &u, nil
}

func (s *Store) RemoverSessao(ctx context.Context, sessaoID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessoes WHERE id = ?`, sessaoID)
	if err != nil {
		return fmt.Errorf("remover sessao: %w", err)
	}

	return nil
}

// InserirEvento grava um evento e apaga os mais antigos que passarem de maxEventos.
func (s *Store) InserirEvento(ctx context.Context, e eventos.Evento) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO eventos (quando_ms, quem, tipo, detalhe) VALUES (?, ?, ?, ?)`,
		e.Quando.UnixMilli(), e.Quem, e.Tipo, e.Detalhe)
	if err != nil {
		return fmt.Errorf("gravar evento: %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`DELETE FROM eventos WHERE id NOT IN (SELECT id FROM eventos ORDER BY id DESC LIMIT ?)`, maxEventos)
	if err != nil {
		return fmt.Errorf("apagar eventos antigos: %w", err)
	}
	return nil
}

// ListarEventos devolve os eventos mais recentes primeiro.
func (s *Store) ListarEventos(ctx context.Context, limite int) ([]eventos.Evento, error) {
	linhas, err := s.db.QueryContext(ctx,
		`SELECT id, quando_ms, quem, tipo, detalhe FROM eventos ORDER BY id DESC LIMIT ?`, limite)
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}
	defer linhas.Close()

	lista := []eventos.Evento{}
	for linhas.Next() {
		var e eventos.Evento
		var ms int64
		if err := linhas.Scan(&e.ID, &ms, &e.Quem, &e.Tipo, &e.Detalhe); err != nil {
			return nil, fmt.Errorf("ler evento: %w", err)
		}
		e.Quando = time.UnixMilli(ms).UTC()
		lista = append(lista, e)
	}
	return lista, linhas.Err()
}

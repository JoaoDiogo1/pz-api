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

	// Temporadas do ranking: a aberta tem fim_ms NULL; ao encerrar, a foto
	// final do ranking fica guardada em JSON.
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS temporadas (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			nome      TEXT NOT NULL,
			inicio_ms INTEGER NOT NULL,
			fim_ms    INTEGER,
			foto      TEXT
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela temporadas: %w", err)
	}

	// Medalhas de honra: dadas à mão pelo admin ("Defendeu a base contra 40 NPCs").
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS honras (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			jogador   TEXT NOT NULL,
			motivo    TEXT NOT NULL,
			por       TEXT NOT NULL,
			quando_ms INTEGER NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela honras: %w", err)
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

// Temporada é um período do ranking (normalmente, um mundo).
type Temporada struct {
	ID     int64
	Nome   string
	Inicio time.Time
	Fim    *time.Time // nil = é a temporada atual
	Foto   string     // ranking final em JSON; vazio na atual
}

// TemporadaAtual devolve a temporada aberta, ou nil se não houver nenhuma.
func (s *Store) TemporadaAtual(ctx context.Context) (*Temporada, error) {
	lista, err := s.consultarTemporadas(ctx, `WHERE fim_ms IS NULL ORDER BY id DESC LIMIT 1`)
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return &lista[0], nil
}

// ListarTemporadas devolve todas, da mais recente para a mais antiga.
func (s *Store) ListarTemporadas(ctx context.Context) ([]Temporada, error) {
	return s.consultarTemporadas(ctx, `ORDER BY id DESC`)
}

// AbrirTemporada encerra a atual (se houver) com a foto final e abre uma
// nova, numa transação só: nunca ficam duas abertas.
func (s *Store) AbrirTemporada(ctx context.Context, nome string, inicio, agora time.Time, fotoDaAnterior string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`UPDATE temporadas SET fim_ms = ?, foto = ? WHERE fim_ms IS NULL`,
		agora.UnixMilli(), fotoDaAnterior); err != nil {
		return fmt.Errorf("encerrar temporada: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO temporadas (nome, inicio_ms) VALUES (?, ?)`, nome, inicio.UnixMilli()); err != nil {
		return fmt.Errorf("criar temporada: %w", err)
	}
	return tx.Commit()
}

func (s *Store) consultarTemporadas(ctx context.Context, resto string) ([]Temporada, error) {
	linhas, err := s.db.QueryContext(ctx, `SELECT id, nome, inicio_ms, fim_ms, foto FROM temporadas `+resto)
	if err != nil {
		return nil, fmt.Errorf("listar temporadas: %w", err)
	}
	defer linhas.Close()
	lista := []Temporada{}
	for linhas.Next() {
		var t Temporada
		var inicio int64
		var fim sql.NullInt64
		var foto sql.NullString
		if err := linhas.Scan(&t.ID, &t.Nome, &inicio, &fim, &foto); err != nil {
			return nil, fmt.Errorf("ler temporada: %w", err)
		}
		t.Inicio = time.UnixMilli(inicio).UTC()
		if fim.Valid {
			f := time.UnixMilli(fim.Int64).UTC()
			t.Fim = &f
		}
		t.Foto = foto.String
		lista = append(lista, t)
	}
	return lista, linhas.Err()
}

// Honra é uma medalha de honra dada pelo admin.
type Honra struct {
	ID      int64
	Jogador string
	Motivo  string
	Por     string // username de quem deu
	Quando  time.Time
}

// InserirHonra guarda uma medalha de honra.
func (s *Store) InserirHonra(ctx context.Context, h Honra) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO honras (jogador, motivo, por, quando_ms) VALUES (?, ?, ?, ?)`,
		h.Jogador, h.Motivo, h.Por, h.Quando.UnixMilli())
	if err != nil {
		return fmt.Errorf("inserir honra: %w", err)
	}
	return nil
}

// ListarHonras devolve as honras dadas a partir de desde (zero = todas), da
// mais antiga para a mais recente.
func (s *Store) ListarHonras(ctx context.Context, desde time.Time) ([]Honra, error) {
	var minimo int64
	if !desde.IsZero() {
		minimo = desde.UnixMilli()
	}
	linhas, err := s.db.QueryContext(ctx,
		`SELECT id, jogador, motivo, por, quando_ms FROM honras WHERE quando_ms >= ? ORDER BY quando_ms, id`, minimo)
	if err != nil {
		return nil, fmt.Errorf("listar honras: %w", err)
	}
	defer linhas.Close()
	lista := []Honra{}
	for linhas.Next() {
		var h Honra
		var quando int64
		if err := linhas.Scan(&h.ID, &h.Jogador, &h.Motivo, &h.Por, &quando); err != nil {
			return nil, fmt.Errorf("ler honra: %w", err)
		}
		h.Quando = time.UnixMilli(quando).UTC()
		lista = append(lista, h)
	}
	return lista, linhas.Err()
}

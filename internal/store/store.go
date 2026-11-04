package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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

	// Medalhas de honra da versão anterior. A tabela fica (vazia) só para a
	// migração abaixo; as medalhas agora vivem em condecoracoes.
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

	// Condecorações: qualquer medalha do catálogo dada pelo admin
	// ("heroico:heroi", "trilha:atirador" com nível...). Pode repetir.
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS condecoracoes (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			jogador   TEXT NOT NULL,
			medalha   TEXT NOT NULL,
			nivel     INTEGER NOT NULL DEFAULT 0,
			motivo    TEXT NOT NULL DEFAULT '',
			por       TEXT NOT NULL,
			quando_ms INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_condecoracoes_quando ON condecoracoes(quando_ms);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela condecoracoes: %w", err)
	}

	// Visual do nome que o admin personalizou (um por jogador).
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS visuais (
			jogador   TEXT PRIMARY KEY,
			cor       TEXT NOT NULL DEFAULT '',
			efeito    TEXT NOT NULL DEFAULT '',
			emojis    TEXT NOT NULL DEFAULT '[]',
			titulo    TEXT NOT NULL DEFAULT '',
			por       TEXT NOT NULL,
			quando_ms INTEGER NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela visuais: %w", err)
	}

	// Tag que cada jogador mostra em cima do personagem no jogo (mod PZ API
	// Ponte). Sem linha = automática.
	_, err = s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS tags_jogo (
			jogador   TEXT PRIMARY KEY,
			tag       TEXT NOT NULL,
			por       TEXT NOT NULL,
			quando_ms INTEGER NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("criar tabela tags_jogo: %w", err)
	}

	return s.migrarHonras(ctx)
}

// migrarHonras passa as medalhas de honra antigas para condecoracoes como
// "Medalha de Honra" (lendária). Roda uma vez: depois a tabela fica vazia.
func (s *Store) migrarHonras(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrar honras: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO condecoracoes (jogador, medalha, nivel, motivo, por, quando_ms)
		SELECT jogador, ?, 0, motivo, por, quando_ms FROM honras ORDER BY quando_ms, id`, MedalhaDeHonra); err != nil {
		return fmt.Errorf("migrar honras: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM honras`); err != nil {
		return fmt.Errorf("migrar honras: %w", err)
	}
	return tx.Commit()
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

// MedalhaDeHonra é o id da Medalha de Honra no catálogo do ranking.
const MedalhaDeHonra = "heroico:honra"

// ErrNaoEncontrado: o registro pedido não existe.
var ErrNaoEncontrado = errors.New("não encontrado")

// Condecoracao é uma medalha do catálogo dada pelo admin.
type Condecoracao struct {
	ID      int64
	Jogador string
	Medalha string // id do catálogo: "heroico:heroi", "trilha:atirador"...
	Nivel   int    // só trilhas: 1 bronze ... 4 diamante
	Motivo  string
	Por     string // username de quem deu
	Quando  time.Time
}

// InserirCondecoracao guarda uma medalha e devolve o id.
func (s *Store) InserirCondecoracao(ctx context.Context, c Condecoracao) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO condecoracoes (jogador, medalha, nivel, motivo, por, quando_ms) VALUES (?, ?, ?, ?, ?, ?)`,
		c.Jogador, c.Medalha, c.Nivel, c.Motivo, c.Por, c.Quando.UnixMilli())
	if err != nil {
		return 0, fmt.Errorf("inserir condecoração: %w", err)
	}
	return res.LastInsertId()
}

// BuscarCondecoracao acha uma medalha dada pelo id.
func (s *Store) BuscarCondecoracao(ctx context.Context, id int64) (Condecoracao, error) {
	var c Condecoracao
	var quando int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, jogador, medalha, nivel, motivo, por, quando_ms FROM condecoracoes WHERE id = ?`, id).
		Scan(&c.ID, &c.Jogador, &c.Medalha, &c.Nivel, &c.Motivo, &c.Por, &quando)
	if errors.Is(err, sql.ErrNoRows) {
		return Condecoracao{}, ErrNaoEncontrado
	}
	if err != nil {
		return Condecoracao{}, fmt.Errorf("buscar condecoração: %w", err)
	}
	c.Quando = time.UnixMilli(quando).UTC()
	return c, nil
}

// RemoverCondecoracao tira uma medalha dada por engano.
func (s *Store) RemoverCondecoracao(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM condecoracoes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("remover condecoração: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// ListarCondecoracoes devolve as medalhas dadas a partir de desde (zero =
// todas), da mais antiga para a mais recente.
func (s *Store) ListarCondecoracoes(ctx context.Context, desde time.Time) ([]Condecoracao, error) {
	var minimo int64
	if !desde.IsZero() {
		minimo = desde.UnixMilli()
	}
	linhas, err := s.db.QueryContext(ctx,
		`SELECT id, jogador, medalha, nivel, motivo, por, quando_ms FROM condecoracoes WHERE quando_ms >= ? ORDER BY quando_ms, id`, minimo)
	if err != nil {
		return nil, fmt.Errorf("listar condecorações: %w", err)
	}
	defer linhas.Close()
	lista := []Condecoracao{}
	for linhas.Next() {
		var c Condecoracao
		var quando int64
		if err := linhas.Scan(&c.ID, &c.Jogador, &c.Medalha, &c.Nivel, &c.Motivo, &c.Por, &quando); err != nil {
			return nil, fmt.Errorf("ler condecoração: %w", err)
		}
		c.Quando = time.UnixMilli(quando).UTC()
		lista = append(lista, c)
	}
	return lista, linhas.Err()
}

// Visual é o nome personalizado pelo admin. Campo vazio = automático.
type Visual struct {
	Jogador string // sempre em minúsculas
	Cor     string
	Efeito  string
	Emojis  []string
	Titulo  string
	Por     string
	Quando  time.Time
}

// SalvarVisual grava (ou troca) o visual de um jogador.
func (s *Store) SalvarVisual(ctx context.Context, v Visual) error {
	if v.Emojis == nil {
		v.Emojis = []string{}
	}
	emojis, err := json.Marshal(v.Emojis)
	if err != nil {
		return fmt.Errorf("salvar visual: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO visuais (jogador, cor, efeito, emojis, titulo, por, quando_ms) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(jogador) DO UPDATE SET cor = excluded.cor, efeito = excluded.efeito, emojis = excluded.emojis,
			titulo = excluded.titulo, por = excluded.por, quando_ms = excluded.quando_ms`,
		strings.ToLower(v.Jogador), v.Cor, v.Efeito, string(emojis), v.Titulo, v.Por, v.Quando.UnixMilli())
	if err != nil {
		return fmt.Errorf("salvar visual: %w", err)
	}
	return nil
}

// RemoverVisual volta o nome do jogador ao automático.
func (s *Store) RemoverVisual(ctx context.Context, jogador string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM visuais WHERE jogador = ?`, strings.ToLower(jogador)); err != nil {
		return fmt.Errorf("remover visual: %w", err)
	}
	return nil
}

// ListarVisuais devolve todos os nomes personalizados.
func (s *Store) ListarVisuais(ctx context.Context) ([]Visual, error) {
	linhas, err := s.db.QueryContext(ctx, `SELECT jogador, cor, efeito, emojis, titulo, por, quando_ms FROM visuais ORDER BY jogador`)
	if err != nil {
		return nil, fmt.Errorf("listar visuais: %w", err)
	}
	defer linhas.Close()
	lista := []Visual{}
	for linhas.Next() {
		var v Visual
		var emojis string
		var quando int64
		if err := linhas.Scan(&v.Jogador, &v.Cor, &v.Efeito, &emojis, &v.Titulo, &v.Por, &quando); err != nil {
			return nil, fmt.Errorf("ler visual: %w", err)
		}
		if err := json.Unmarshal([]byte(emojis), &v.Emojis); err != nil {
			v.Emojis = []string{}
		}
		v.Quando = time.UnixMilli(quando).UTC()
		lista = append(lista, v)
	}
	return lista, linhas.Err()
}

// SalvarTagJogo grava a tag que o jogador mostra no jogo ("auto" apaga a
// escolha e volta para a automática).
func (s *Store) SalvarTagJogo(ctx context.Context, jogador, tag, por string, quando time.Time) error {
	jogador = strings.ToLower(jogador)
	var err error
	if tag == "" || tag == "auto" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM tags_jogo WHERE jogador = ?`, jogador)
	} else {
		_, err = s.db.ExecContext(ctx, `
			INSERT INTO tags_jogo (jogador, tag, por, quando_ms) VALUES (?, ?, ?, ?)
			ON CONFLICT(jogador) DO UPDATE SET tag = excluded.tag, por = excluded.por, quando_ms = excluded.quando_ms`,
			jogador, tag, por, quando.UnixMilli())
	}
	if err != nil {
		return fmt.Errorf("salvar tag do jogo: %w", err)
	}
	return nil
}

// ListarTagsJogo devolve as tags escolhidas: nome do jogador em minúsculas → tag.
func (s *Store) ListarTagsJogo(ctx context.Context) (map[string]string, error) {
	linhas, err := s.db.QueryContext(ctx, `SELECT jogador, tag FROM tags_jogo`)
	if err != nil {
		return nil, fmt.Errorf("listar tags do jogo: %w", err)
	}
	defer linhas.Close()
	tags := map[string]string{}
	for linhas.Next() {
		var jogador, tag string
		if err := linhas.Scan(&jogador, &tag); err != nil {
			return nil, fmt.Errorf("ler tag do jogo: %w", err)
		}
		tags[jogador] = tag
	}
	return tags, linhas.Err()
}

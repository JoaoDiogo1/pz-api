package store

import (
	"context"
	"testing"
	"time"
)

func abrirTeste(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir() + "/teste.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CriarTabelas(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCondecoracoes(t *testing.T) {
	s := abrirTeste(t)
	ctx := context.Background()
	if lista, err := s.ListarCondecoracoes(ctx, time.Time{}); err != nil || len(lista) != 0 {
		t.Fatalf("banco novo: %v, %v", lista, err)
	}
	t1 := time.Date(2026, 10, 10, 20, 0, 0, 0, time.UTC)
	t2 := t1.AddDate(0, 0, 10)
	var ids []int64
	for _, c := range []Condecoracao{
		{Jogador: "Ana", Medalha: "heroico:heroi", Motivo: "Salvou a Bia", Por: "diogo", Quando: t2},
		{Jogador: "Bia", Medalha: "trilha:atirador", Nivel: 3, Por: "diogo", Quando: t1},
		{Jogador: "Ana", Medalha: "heroico:heroi", Por: "diogo", Quando: t2.Add(time.Minute)},
	} {
		id, err := s.InserirCondecoracao(ctx, c)
		if err != nil || id == 0 {
			t.Fatal(id, err)
		}
		ids = append(ids, id)
	}
	todas, err := s.ListarCondecoracoes(ctx, time.Time{})
	if err != nil || len(todas) != 3 || todas[0].Jogador != "Bia" || todas[0].Nivel != 3 || !todas[1].Quando.Equal(t2) || todas[1].Motivo != "Salvou a Bia" {
		t.Fatalf("todas = %+v, %v (da mais antiga para a mais recente)", todas, err)
	}
	recentes, err := s.ListarCondecoracoes(ctx, t1.Add(time.Hour))
	if err != nil || len(recentes) != 2 {
		t.Errorf("desde = %+v, %v", recentes, err)
	}
	if c, err := s.BuscarCondecoracao(ctx, ids[0]); err != nil || c.Medalha != "heroico:heroi" {
		t.Errorf("buscar = %+v, %v", c, err)
	}
	if err := s.RemoverCondecoracao(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoverCondecoracao(ctx, ids[0]); err != ErrNaoEncontrado {
		t.Errorf("remover de novo = %v", err)
	}
	if _, err := s.BuscarCondecoracao(ctx, ids[0]); err != ErrNaoEncontrado {
		t.Errorf("buscar removida = %v", err)
	}
}

func TestMigrarHonras(t *testing.T) {
	s := abrirTeste(t)
	ctx := context.Background()
	quando := time.Date(2026, 11, 1, 22, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO honras (jogador, motivo, por, quando_ms) VALUES ('Ana', 'Defendeu a base', 'diogo', ?)`, quando.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// A API reinicia: CriarTabelas roda de novo e migra.
	for range 2 {
		if err := s.CriarTabelas(ctx); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := s.ListarCondecoracoes(ctx, time.Time{})
	if err != nil || len(lista) != 1 || lista[0].Medalha != MedalhaDeHonra || lista[0].Motivo != "Defendeu a base" || !lista[0].Quando.Equal(quando) {
		t.Fatalf("migradas = %+v, %v (uma só, mesmo rodando duas vezes)", lista, err)
	}
}

func TestVisuais(t *testing.T) {
	s := abrirTeste(t)
	ctx := context.Background()
	agora := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
	if err := s.SalvarVisual(ctx, Visual{Jogador: "Sly", Cor: "vermelho", Efeito: "sangue", Emojis: []string{"💀", "🩸"}, Titulo: "O Açougueiro", Por: "diogo", Quando: agora}); err != nil {
		t.Fatal(err)
	}
	if err := s.SalvarVisual(ctx, Visual{Jogador: "sly", Efeito: "brilho", Por: "diogo", Quando: agora}); err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListarVisuais(ctx)
	if err != nil || len(lista) != 1 || lista[0].Jogador != "sly" || lista[0].Cor != "" || lista[0].Efeito != "brilho" || len(lista[0].Emojis) != 0 {
		t.Fatalf("visuais = %+v, %v (o segundo troca o primeiro)", lista, err)
	}
	if err := s.RemoverVisual(ctx, "SLY"); err != nil {
		t.Fatal(err)
	}
	if lista, _ := s.ListarVisuais(ctx); len(lista) != 0 {
		t.Errorf("depois de remover = %+v", lista)
	}
}

func TestTagsJogo(t *testing.T) {
	s := abrirTeste(t)
	ctx := context.Background()
	agora := time.Date(2026, 11, 3, 22, 0, 0, 0, time.UTC)
	if err := s.SalvarTagJogo(ctx, "Diogo", "trilha:matador", "diogo", agora); err != nil {
		t.Fatal(err)
	}
	if err := s.SalvarTagJogo(ctx, "diogo", "condecoracao:sombrio:banho-de-sangue", "admin", agora); err != nil {
		t.Fatal(err)
	}
	if err := s.SalvarTagJogo(ctx, "Bia", "nenhuma", "bia", agora); err != nil {
		t.Fatal(err)
	}
	tags, err := s.ListarTagsJogo(ctx)
	if err != nil || len(tags) != 2 || tags["diogo"] != "condecoracao:sombrio:banho-de-sangue" || tags["bia"] != "nenhuma" {
		t.Fatalf("tags = %v, %v", tags, err)
	}
	// "auto" apaga a escolha.
	if err := s.SalvarTagJogo(ctx, "BIA", "auto", "bia", agora); err != nil {
		t.Fatal(err)
	}
	if tags, _ := s.ListarTagsJogo(ctx); len(tags) != 1 {
		t.Errorf("depois de auto = %v", tags)
	}
}

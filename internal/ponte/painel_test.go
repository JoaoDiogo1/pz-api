package ponte

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ranking"
)

func TestTextoDoJogo(t *testing.T) {
	casos := map[string]string{
		"Olho de Águia":            "Olho de Aguia",
		"Mão na Graxa 🔧":           "Mao na Graxa",
		"a|b":                      "a/b",
		"  muito   espaço\tlivre ": "muito espaco livre",
		"Caçador Noturno":          "Cacador Noturno",
	}
	for entrada, quero := range casos {
		if got := TextoDoJogo(entrada, 40); got != quero {
			t.Errorf("TextoDoJogo(%q) = %q, queria %q", entrada, got, quero)
		}
	}
	if got := TextoDoJogo("abcdefghij", 4); got != "abcd" {
		t.Errorf("corte = %q", got)
	}
}

func rankingCom(conds ...ranking.Condecoracao) ranking.Ranking {
	return ranking.Ranking{Jogadores: []ranking.Jogador{
		{Nome: "diogo", Condecoracoes: conds, Aparencia: ranking.Aparencia{Titulo: "Apache", Cor: "vermelho"}, Patente: ranking.Patente{Nome: "Batedor", Icone: "🎯"}},
		{Nome: "Bia", Patente: ranking.Patente{Nome: "Novato"}},
	}}
}

func linhasDe(conteudo []byte, prefixo string) []string {
	var saida []string
	for _, l := range strings.Split(string(conteudo), "\n") {
		if strings.HasPrefix(l, prefixo) {
			saida = append(saida, l)
		}
	}
	return saida
}

func TestPainelTagsEAvisos(t *testing.T) {
	t0 := time.Date(2026, 11, 3, 22, 0, 0, 0, time.UTC)
	p := NewPainel()
	olho := ranking.Condecoracao{ID: 1, Medalha: "heroico:olho-de-aguia", Nome: "Olho de Águia", Raridade: ranking.RaridadeComum}

	// Primeiro cálculo: só aprende, não anuncia o que já existia.
	c := p.Montar(rankingCom(olho), nil, t0)
	if !strings.HasPrefix(string(c), "V|1|") {
		t.Fatalf("sem cabeçalho: %q", c)
	}
	if tags := linhasDe(c, "T|"); len(tags) != 1 || tags[0] != "T|diogo|Apache|0.94|0.27|0.27|e-2b50" {
		t.Errorf("tags = %v", tags)
	}
	if a := linhasDe(c, "A|"); len(a) != 0 {
		t.Errorf("primeiro cálculo não devia avisar: %v", a)
	}

	// A Bia escolheu a patente; o diogo ganhou uma épica sombria.
	banho := ranking.Condecoracao{ID: 2, Medalha: "sombrio:banho-de-sangue", Nome: "Banho de Sangue", Icone: "🩸", Lado: "sombrio", Raridade: ranking.RaridadeSombriaEpica, Pontos: 75}
	c = p.Montar(rankingCom(olho, banho), map[string]string{"bia": "patente"}, t0.Add(time.Minute))
	if tags := linhasDe(c, "T|"); len(tags) != 2 || tags[0] != "T|Bia|Novato|0.95|0.95|0.95|e-1f396" {
		t.Errorf("tags = %v", tags)
	}
	avisos := linhasDe(c, "A|")
	if len(avisos) != 1 || !strings.HasSuffix(avisos[0], "|diogo|Banho de Sangue|0.94|0.27|0.27|1|e-1fa78|SOMBRIA EPICA|3|75") {
		t.Fatalf("avisos = %v", avisos)
	}
	id := strings.Split(avisos[0], "|")[1]

	// O aviso fica no arquivo por 30 min com o mesmo id, e depois some.
	c = p.Montar(rankingCom(olho, banho), nil, t0.Add(20*time.Minute))
	if a := linhasDe(c, "A|"); len(a) != 1 || strings.Split(a[0], "|")[1] != id {
		t.Errorf("aviso devia continuar igual: %v", a)
	}
	c = p.Montar(rankingCom(olho, banho), nil, t0.Add(40*time.Minute))
	if a := linhasDe(c, "A|"); len(a) != 0 {
		t.Errorf("aviso velho devia sair: %v", a)
	}

	// Outro painel (API reiniciada) aprende de novo e não repete.
	p2 := NewPainel()
	p2.Montar(rankingCom(olho, banho), nil, t0)
	if a := linhasDe(p2.Montar(rankingCom(olho, banho), nil, t0.Add(time.Minute)), "A|"); len(a) != 0 {
		t.Errorf("reiniciar não devia anunciar de novo: %v", a)
	}
}

func TestGravarPainel(t *testing.T) {
	pasta := t.TempDir()
	if err := GravarPainel(pasta, []byte("V|1|0\n")); err != nil {
		t.Fatal(err)
	}
	dados, err := os.ReadFile(filepath.Join(pasta, ArquivoPainel))
	if err != nil || string(dados) != "V|1|0\n" {
		t.Fatalf("lido %q, %v", dados, err)
	}
	info, _ := os.Stat(filepath.Join(pasta, ArquivoPainel))
	if info.Mode().Perm() != 0o644 {
		t.Errorf("permissão = %v", info.Mode().Perm())
	}
	sobras, _ := filepath.Glob(filepath.Join(pasta, ".pzapi_painel-*"))
	if len(sobras) != 0 {
		t.Errorf("sobrou temporário: %v", sobras)
	}
	if err := GravarPainel(filepath.Join(pasta, "nao-existe"), []byte("x")); err == nil {
		t.Error("pasta inexistente devia dar erro")
	}
}

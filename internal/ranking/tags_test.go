package ranking

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func jogadorComMedalhas() Jogador {
	return Jogador{
		Nome: "Ana",
		Condecoracoes: []Condecoracao{
			{ID: 7, Medalha: "heroico:olho-de-aguia", Nome: "Olho de Águia", Raridade: RaridadeComum},
			{ID: -1, Medalha: "sombrio:banho-de-sangue", Nome: "Banho de Sangue", Icone: "🩸", Lado: LadoSombrio, Raridade: RaridadeSombriaEpica, Pontos: 75, Quando: time.Date(2026, 11, 3, 2, 0, 0, 0, time.UTC)},
			{ID: 9, Medalha: "heroico:olho-de-aguia", Nome: "Olho de Águia", Raridade: RaridadeComum},
		},
		Trilhas:    []Trilha{{ID: "matador", Nome: "Matador", Nivel: 2, NomeNivel: "Prata"}, {ID: "chef", Nome: "Chef"}},
		Especiais:  []Conquista{{ID: "coruja", Nome: "Coruja", Obtida: true}, {ID: "imortal", Nome: "Imortal"}},
		Conquistas: []Conquista{{ID: "primeiro", Nome: "Primeiro sangue", Obtida: true}},
		Patente:    Patente{Nome: "Batedor"},
		Titulos:    []string{"Pontaria"},
	}
}

func TestOpcoesDeTag(t *testing.T) {
	j := jogadorComMedalhas()
	ids := []string{}
	for _, o := range OpcoesDeTag(j) {
		ids = append(ids, o.ID)
	}
	quero := []string{"condecoracao:sombrio:banho-de-sangue", "condecoracao:heroico:olho-de-aguia", "trilha:matador", "especial:coruja", "especialista:Pontaria", "patente", "conquista:primeiro"}
	if len(ids) != len(quero) {
		t.Fatalf("opções = %v, queria %v", ids, quero)
	}
	for i := range quero {
		if ids[i] != quero[i] {
			t.Fatalf("opções = %v, queria %v", ids, quero)
		}
	}
	// Título do admin entra primeiro, na cor do nome.
	j.Aparencia = Aparencia{Titulo: "Apache", Cor: "vermelho"}
	if o := OpcoesDeTag(j)[0]; o.ID != "titulo" || o.Texto != "Apache" || o.Cor != "vermelho" {
		t.Errorf("primeira opção = %+v", o)
	}
}

func TestTagDoJogador(t *testing.T) {
	j := jogadorComMedalhas()
	if tag, ok := TagDoJogador(j, ""); !ok || tag.ID != "condecoracao:sombrio:banho-de-sangue" || tag.Cor != "vermelho" {
		t.Errorf("automática = %+v %v", tag, ok)
	}
	if tag, ok := TagDoJogador(j, "trilha:matador"); !ok || tag.Texto != "Matador Prata" {
		t.Errorf("escolhida = %+v %v", tag, ok)
	}
	if _, ok := TagDoJogador(j, TagNenhuma); ok {
		t.Error("nenhuma devia ficar sem tag")
	}
	// Escolha que ele não tem mais volta para a automática.
	if tag, _ := TagDoJogador(j, "trilha:chef"); tag.ID != "condecoracao:sombrio:banho-de-sangue" {
		t.Errorf("escolha inválida = %+v", tag)
	}
	if !TagValida(j, "especial:coruja") || TagValida(j, "especial:imortal") || !TagValida(j, TagAutomatica) {
		t.Error("TagValida errada")
	}
	// Sem condecoração nem título: sem tag automática (a patente só se escolher).
	if _, ok := TagDoJogador(Jogador{Nome: "Bia", Patente: Patente{Nome: "Novato"}}, ""); ok {
		t.Error("sem condecoração a automática fica vazia")
	}
}

func TestConquistadosDe(t *testing.T) {
	j := jogadorComMedalhas()
	chaves := map[string]Conquistado{}
	for _, c := range ConquistadosDe(j) {
		chaves[c.Chave] = c
	}
	for _, k := range []string{"c|7", "c|9", "c|sombrio:banho-de-sangue|2026-11-02", "t|matador|1", "t|matador|2", "e|coruja", "q|primeiro", "p|Batedor"} {
		if _, ok := chaves[k]; !ok {
			t.Errorf("falta a chave %q em %v", k, chaves)
		}
	}
	if chaves["c|7"].Chat || !chaves["c|sombrio:banho-de-sangue|2026-11-02"].Chat || chaves["t|matador|2"].Chat {
		t.Error("chat: comuns e prata ficam só em cima da cabeça; a épica vai para o chat")
	}
	if b := chaves["c|sombrio:banho-de-sangue|2026-11-02"]; b.Pixel != "e-1fa78" || b.Rotulo != "SOMBRIA EPICA" || b.Forca != 3 || b.Pontos != 75 {
		t.Errorf("aviso do banho = %+v", b)
	}
	if chaves["t|matador|2"].Texto != "Matador Prata" {
		t.Errorf("texto do nível = %q", chaves["t|matador|2"].Texto)
	}
}

// Todo ícone usado existe no mod e na prévia do painel: os de cada medalha
// do catálogo, de cada patente e os padrões.
func TestIconesDoJogoExistem(t *testing.T) {
	existe := func(pixel string) bool {
		for _, pasta := range []string{"../../mod/PzApiPonte/Contents/mods/PzApiPonte/42/media/textures/PzApiPonte", "../../frontend/src/ranking/icones"} {
			if _, err := os.Stat(filepath.Join(pasta, pixel+".png")); err != nil {
				return false
			}
		}
		return true
	}
	if got := PixelDoEmoji("🛡️"); got != "e-1f6e1" {
		t.Errorf("PixelDoEmoji(escudo) = %q", got)
	}
	if got := PixelDoEmoji(""); got != "" {
		t.Errorf("sem emoji = %q", got)
	}
	usados := map[string]string{}
	for _, it := range Catalogo() {
		usados[it.ID] = pixelDaCondecoracao(it.Icone, it.Lado)
	}
	for _, p := range patentes {
		usados["patente:"+p.nome] = pixelDe(p.icone, emojiMedalha)
	}
	for _, e := range []string{emojiTitulo, emojiEspecialista, emojiHeroico, emojiSombrio, emojiMeioAMeio, emojiMedalha} {
		usados["padrão "+e] = PixelDoEmoji(e)
	}
	for quem, pixel := range usados {
		if !existe(pixel) {
			t.Errorf("%s: falta o ícone %s.png (rode python3 docs/arte/icones_do_jogo.py)", quem, pixel)
		}
	}
}

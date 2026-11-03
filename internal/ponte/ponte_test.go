package ponte

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLerArquivosDoMod(t *testing.T) {
	pasta := t.TempDir()
	l := NewLeitor(pasta)
	d, err := l.Ler()
	if err != nil || len(d.Eventos) != 0 || len(d.Fichas) != 0 {
		t.Fatalf("sem arquivos: %+v, %v", d, err)
	}
	eventos := strings.Join([]string{
		`{"jogador":"Apach","t":1793729185193,"tipo":"entrou","versao":"0.2.0"}`,
		`{"alvo":"zumbi","corredor":false,"fogo":false,"furtivo":true,"carro":true,"jogador":"Apach","t":1793729677940,"tipo":"morte_srv","x":10982,"y":6749}`,
		`{"jogador":"Apach","t":1793729`, // linha cortada (o jogo caiu): pula
		``,
		`{"alvo":"npc","jogador":"Apach","t":1793729682526,"tipo":"morte_srv"}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(pasta, ArquivoEventos), []byte(eventos), 0o644); err != nil {
		t.Fatal(err)
	}
	fotos := `{"atualizado":1,"jogadores":{"Apach":{"recebida_em":1793729746805,"contadores":{"guardou_base":3,"metros_com_amigos":700},"nome":"Beau Ferry","zumbis":2}},"versao":"0.2.0"}`
	if err := os.WriteFile(filepath.Join(pasta, ArquivoFotos), []byte(fotos), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err = l.Ler()
	if err != nil || len(d.Eventos) != 3 {
		t.Fatalf("eventos = %+v, %v", d.Eventos, err)
	}
	if e := d.Eventos[1]; e.Tipo != "morte_srv" || !e.Carro || !e.Furtivo || e.Alvo != "zumbi" {
		t.Errorf("evento = %+v", e)
	}
	if r := d.Resumos["Apach"]; r.MetrosComAmigos != 700 || r.GuardouBase != 3 {
		t.Errorf("resumo = %+v", r)
	}
	ficha, quando, ok := d.FichaDe("apach")
	if !ok || !strings.Contains(string(ficha), "Beau Ferry") || !quando.Equal(time.UnixMilli(1793729746805).UTC()) {
		t.Errorf("ficha = %s %v %v", ficha, quando, ok)
	}
	if _, _, ok := d.FichaDe("ninguem"); ok {
		t.Error("achou ficha de quem não tem")
	}

	// Fotos no meio da gravação: sem fichas, sem erro.
	if err := os.WriteFile(filepath.Join(pasta, ArquivoFotos), []byte(`{"jogadores":{"Apa`), 0o644); err != nil {
		t.Fatal(err)
	}
	if d, err = l.Ler(); err != nil || len(d.Fichas) != 0 || len(d.Eventos) != 3 {
		t.Errorf("fotos cortadas: %d fichas, %v", len(d.Fichas), err)
	}
}

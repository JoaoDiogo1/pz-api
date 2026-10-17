package mundo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sandboxExemplo = `SandboxVars = {
    VERSION = 6,
    -- Se mudares isto, também defines a opção avançada. Padrão = Normal
    -- 1 = Louca
    -- 4 = Normal
    -- 6 = Nenhum
    Zombies = 4,
    -- Quanto tempo depois da data de início a água acaba. Mín.: -1 Máx.: 2147483647 Padrão: 14
    WaterShutModifier = 14,
    ElecShutModifier = -1,
    -- Qualquer alimento que possa apodrecer. Mín.: 0,00 Máx.: 4,00 Padrão: 0,80
    FoodLootNew = 0.8,
    HoursForLootRespawn = 0,
    LootItemRemovalList = "",
    StarterKit = false,
    ZombieLore = {
        -- Velocidade de movimento dos zombies. Padrão = Aleatório
        -- 1 = Corredores
        -- 4 = Aleatório
        Speed = 1,
        -- Comentário que não pertence à linha de baixo
    },
    ZombieConfig = {
        PopulationMultiplier = 0.65,
    },
    Basement = {
        SpawnFrequency = 4,
    },
}
`

const iniExemplo = `# configuração do servidor
Password=segredo-do-servidor
RCONPassword=outro-segredo
Mods=Viewpoint;ZombieBuddy;;\Viewpoint;ModLocal
Map=Muldraugh, KY
Open=false
WorkshopItems=111;222;333;abc
`

func escrever(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func montar(t *testing.T) (*Leitor, string) {
	t.Helper()
	dir := t.TempDir()
	ini := filepath.Join(dir, "Server", "servertest.ini")
	escrever(t, ini, iniExemplo)
	escrever(t, filepath.Join(dir, "Server", "servertest_SandboxVars.lua"), sandboxExemplo)
	ws := filepath.Join(dir, "workshop")
	escrever(t, filepath.Join(ws, "111", "mods", "Viewpoint", "42", "mod.info"), "name=Project Viewpoint\nid=Viewpoint\n")
	escrever(t, filepath.Join(ws, "222", "mods", "ZB", "mod.info"), "name=ZombieBuddy\nid=ZombieBuddy\n")
	console := filepath.Join(dir, "server-console.txt")
	escrever(t, console, "LOG  : General > iniciando\nLOG  : General > version=42.20.3 demo=false\n")
	return New(Config{Ini: ini, Workshop: ws, Console: console}), dir
}

func TestLerMundoCompleto(t *testing.T) {
	l, _ := montar(t)
	m, err := l.Ler()
	if err != nil {
		t.Fatal(err)
	}
	if m.Versao != "42.20.3" {
		t.Errorf("versão = %q", m.Versao)
	}
	if len(m.Mapa) != 1 || m.Mapa[0] != "Muldraugh, KY" {
		t.Errorf("mapa = %v", m.Mapa)
	}
	if len(m.Workshop) != 3 {
		t.Fatalf("workshop = %+v (o id 'abc' devia ser ignorado)", m.Workshop)
	}
	if m.Workshop[0].Nome != "Project Viewpoint" || strings.Join(m.Workshop[0].Mods, ",") != "Viewpoint" {
		t.Errorf("item 111 = %+v", m.Workshop[0])
	}
	if !strings.HasSuffix(m.Workshop[1].Link, "?id=222") || m.Workshop[2].Nome != "" {
		t.Errorf("itens = %+v", m.Workshop)
	}
	if strings.Join(m.ModsSoltos, ",") != "ModLocal" {
		t.Errorf("mods soltos = %v", m.ModsSoltos)
	}
}

func TestNenhumaSenhaDoIniSaiNaResposta(t *testing.T) {
	l, _ := montar(t)
	m, err := l.Ler()
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := json.Marshal(m)
	for _, proibido := range []string{"segredo", "RCON", "Password", "Open"} {
		if strings.Contains(string(corpo), proibido) {
			t.Errorf("a resposta contém %q: %s", proibido, corpo)
		}
	}
}

func TestRegrasDestacadas(t *testing.T) {
	l, _ := montar(t)
	m, err := l.Ler()
	if err != nil {
		t.Fatal(err)
	}
	quero := map[string]string{
		"População de zumbis":        "Normal",
		"Multiplicador de população": "0,65×",
		"Velocidade":                 "Corredores",
		"Água acaba no":              "dia 14",
		"Luz acaba no":               "nunca",
		"Loot de comida":             "0,8×",
		"Loot reaparece":             "nunca",
	}
	achei := map[string]string{}
	for _, r := range m.Regras {
		achei[r.Rotulo] = r.Texto
	}
	for rotulo, texto := range quero {
		if achei[rotulo] != texto {
			t.Errorf("%s = %q, esperava %q", rotulo, achei[rotulo], texto)
		}
	}
}

func TestLerSandbox(t *testing.T) {
	opcoes, err := LerSandbox(strings.NewReader(sandboxExemplo))
	if err != nil {
		t.Fatal(err)
	}
	por := map[string]Opcao{}
	for _, o := range opcoes {
		por[o.Chave] = o
	}
	casos := []struct{ chave, valor, texto, descricao string }{
		{"Zombies", "4", "Normal", "Se mudares isto, também defines a opção avançada."},
		{"ZombieLore.Speed", "1", "Corredores", "Velocidade de movimento dos zombies."},
		{"ZombieConfig.PopulationMultiplier", "0.65", "0,65", ""},
		{"Basement.SpawnFrequency", "4", "4", ""},
		{"StarterKit", "false", "Não", ""},
		{"LootItemRemovalList", "", "", ""},
		{"FoodLootNew", "0.8", "0,8", "Qualquer alimento que possa apodrecer."},
	}
	for _, c := range casos {
		o, ok := por[c.chave]
		if !ok {
			t.Errorf("faltou %s", c.chave)
			continue
		}
		if o.Valor != c.valor || o.Texto != c.texto || o.Descricao != c.descricao {
			t.Errorf("%s = {%q %q %q}, esperava {%q %q %q}", c.chave, o.Valor, o.Texto, o.Descricao, c.valor, c.texto, c.descricao)
		}
	}
	// Os grupos fecham direito: nada de "ZombieLore.ZombieConfig...".
	for _, o := range opcoes {
		if strings.Count(o.Chave, ".") > 1 || strings.HasPrefix(o.Chave, "SandboxVars") {
			t.Errorf("chave mal montada: %s", o.Chave)
		}
	}
}

func TestSemSandboxNemWorkshopAindaResponde(t *testing.T) {
	dir := t.TempDir()
	ini := filepath.Join(dir, "servertest.ini")
	escrever(t, ini, "Mods=A\nWorkshopItems=9\nMap=Muldraugh, KY\n")
	m, err := New(Config{Ini: ini}).Ler()
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Regras) != 0 || len(m.Todas) != 0 || len(m.Workshop) != 1 || m.Versao != "" {
		t.Errorf("mundo = %+v", m)
	}
	if strings.Join(m.ModsSoltos, ",") != "A" {
		t.Errorf("mods soltos = %v", m.ModsSoltos)
	}
}

func TestSemIniDaErro(t *testing.T) {
	if _, err := New(Config{Ini: filepath.Join(t.TempDir(), "nao-existe.ini")}).Ler(); err == nil {
		t.Error("esperava erro sem o .ini")
	}
}

func TestCacheDeUmMinuto(t *testing.T) {
	l, dir := montar(t)
	agora := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)
	l.agora = func() time.Time { return agora }
	if _, err := l.Ler(); err != nil {
		t.Fatal(err)
	}
	escrever(t, filepath.Join(dir, "Server", "servertest.ini"), "Map=Outro\n")

	m, _ := l.Ler()
	if m.Mapa[0] != "Muldraugh, KY" {
		t.Errorf("dentro do minuto devia vir do cache, veio %v", m.Mapa)
	}
	agora = agora.Add(validade + time.Second)
	m, _ = l.Ler()
	if m.Mapa[0] != "Outro" {
		t.Errorf("depois do minuto devia reler, veio %v", m.Mapa)
	}
}

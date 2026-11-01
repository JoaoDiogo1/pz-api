package ranking

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Linhas no formato real do B42 (Steam ID trocada por zeros).
const perkExemplo = `[11-07-26 19:11:23.065] [76561190000000001][joao mela cueca][8323,11635,0][Died][Hours Survived: 12].
[17-10-26 15:52:27.906] [76561190000000002][GusNZ][9931,11198,0][Login][Hours Survived: 32].
[17-10-26 15:52:27.906] [76561190000000002][GusNZ][9931,11198,0][Cooking=0, Fitness=5, Strength=5, Woodwork=3, Doctor=0, Sneak=2][Hours Survived: 32].
[17-10-26 15:56:43.641] [76561190000000003][Corvo][7792,11201,0][Login][Hours Survived: 2].
[17-10-26 15:56:43.641] [76561190000000003][Corvo][7792,11201,0][Cooking=0, Fitness=6, Strength=5, Woodwork=3, Doctor=1, Sneak=2][Hours Survived: 2].
[17-10-26 16:03:01.121] [76561190000000003][Corvo][7694,11164,0][Doctor][2][Hours Survived: 3].
[17-10-26 16:20:00.000] [76561190000000004][Violador Games][2599,10895,0][Login][Hours Survived: 40].
[17-10-26 16:40:00.000] [76561190000000004][Violador Games][2599,10895,0][Died][Hours Survived: 41].
linha que não é do PerkLog
[17-10-26 16:41:00.000] [76561190000000004][Violador Games][2599,10895,0][Algo novo do jogo][Hours Survived: 41].
`

var utc = time.UTC

func TestEntenderLinhas(t *testing.T) {
	linhas, err := LerPerkLog(strings.NewReader(perkExemplo), utc, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(linhas) != 9 {
		t.Fatalf("leu %d linhas, esperava 9 (a linha estranha fica de fora)", len(linhas))
	}
	tipos := []Tipo{Morreu, Entrou, Habilidades, Entrou, Habilidades, SubiuNivel, Entrou, Morreu, Outro}
	for i, l := range linhas {
		if l.Tipo != tipos[i] {
			t.Errorf("linha %d: tipo %d, esperava %d", i, l.Tipo, tipos[i])
		}
	}
	if linhas[0].Jogador != "joao mela cueca" || linhas[0].Horas != 12 {
		t.Errorf("morte: %+v", linhas[0])
	}
	if !linhas[1].Quando.Equal(time.Date(2026, 10, 17, 15, 52, 27, 0, utc)) {
		t.Errorf("data: %v", linhas[1].Quando)
	}
	if linhas[2].Habilidades["Woodwork"] != 3 || len(linhas[2].Habilidades) != 6 {
		t.Errorf("habilidades: %v", linhas[2].Habilidades)
	}
	if linhas[5].Habilidades["Doctor"] != 2 || len(linhas[5].Habilidades) != 1 {
		t.Errorf("subiu de nível: %v", linhas[5].Habilidades)
	}
}

func TestDesdeCortaLinhasAntigas(t *testing.T) {
	desde := time.Date(2026, 10, 16, 0, 0, 0, 0, utc)
	linhas, _ := LerPerkLog(strings.NewReader(perkExemplo), utc, desde)
	for _, l := range linhas {
		if l.Jogador == "joao mela cueca" {
			t.Errorf("a morte de julho devia ficar fora da temporada: %+v", l)
		}
	}
}

func TestMontarRanking(t *testing.T) {
	desde := time.Date(2026, 10, 16, 0, 0, 0, 0, utc)
	agora := time.Date(2026, 10, 19, 17, 0, 0, 0, utc)
	linhas, _ := LerPerkLog(strings.NewReader(perkExemplo), utc, desde)
	r := Montar(linhas, desde, agora)

	if r.Desde == nil || !r.Desde.Equal(desde) {
		t.Errorf("desde = %v", r.Desde)
	}
	nomes := []string{}
	for _, j := range r.Jogadores {
		nomes = append(nomes, j.Nome)
	}
	// Vivos primeiro, por horas da vida atual; morto por último.
	if strings.Join(nomes, ",") != "GusNZ,Corvo,Violador Games" {
		t.Fatalf("ordem = %v", nomes)
	}
	gus, corvo, violador := r.Jogadores[0], r.Jogadores[1], r.Jogadores[2]
	if gus.HorasVivo != 32 || !gus.Vivo || gus.SomaNiveis != 5 {
		t.Errorf("GusNZ = %+v (soma sem Fitness/Strength: Woodwork 3 + Sneak 2)", gus)
	}
	if corvo.HorasVivo != 3 || corvo.SomaNiveis != 7 {
		t.Errorf("Corvo = %+v (Woodwork 3 + Doctor 2 + Sneak 2)", corvo)
	}
	if violador.Vivo || violador.Mortes != 1 || violador.MaiorVida != 41 {
		t.Errorf("Violador = %+v", violador)
	}

	esp := map[string]Especialista{}
	for _, e := range r.Especialistas {
		esp[e.Habilidade] = e
	}
	if e := esp["Woodwork"]; e.Nivel != 3 || strings.Join(e.Jogadores, ",") != "Corvo,GusNZ" || e.Rotulo != "Carpintaria" {
		t.Errorf("carpintaria (empate) = %+v", e)
	}
	if e := esp["Fitness"]; e.Nivel != 6 || strings.Join(e.Jogadores, ",") != "Corvo" {
		t.Errorf("condição física acima de 5 = %+v", e)
	}
	if _, ok := esp["Strength"]; ok {
		t.Error("força 5 é o nível inicial e não devia gerar especialista")
	}
	if _, ok := esp["Cooking"]; ok {
		t.Error("nível 0 não gera especialista")
	}

	if len(r.Mortes) != 1 || r.Mortes[0].Jogador != "Violador Games" || r.Mortes[0].Horas != 41 {
		t.Errorf("mural = %+v", r.Mortes)
	}
	if r.DiasSemMortes != 2 {
		t.Errorf("dias sem mortes = %d, esperava 2 (17/10 16:40 até 19/10 17:00)", r.DiasSemMortes)
	}
}

func TestSemMortesContaDesdeOInicio(t *testing.T) {
	desde := time.Date(2026, 10, 10, 0, 0, 0, 0, utc)
	r := Montar(nil, desde, desde.Add(72*time.Hour+time.Minute))
	if r.DiasSemMortes != 3 || len(r.Jogadores) != 0 || r.Mortes == nil || r.Especialistas == nil {
		t.Errorf("ranking vazio = %+v", r)
	}
}

func TestRespostaNaoTemSteamNemPosicao(t *testing.T) {
	linhas, _ := LerPerkLog(strings.NewReader(perkExemplo), utc, time.Time{})
	corpo, _ := json.Marshal(Montar(linhas, time.Time{}, time.Now()))
	for _, proibido := range []string{"7656119", "8323", "11635"} {
		if strings.Contains(string(corpo), proibido) {
			t.Errorf("a resposta contém %q", proibido)
		}
	}
}

func TestLeitorJuntaArquivosEUsaCache(t *testing.T) {
	pasta := t.TempDir()
	escrever := func(nome, conteudo string) {
		t.Helper()
		caminho := filepath.Join(pasta, nome)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	linhas := strings.Split(strings.TrimSpace(perkExemplo), "\n")
	escrever("logs_2026-10-17/2026-10-17_15-50_PerkLog.txt", strings.Join(linhas[1:5], "\n"))
	escrever("2026-10-17_16-10_PerkLog.txt", strings.Join(linhas[5:], "\n"))
	escrever("logs_2026-10-17/2026-10-17_15-50_user.txt", "não é PerkLog")

	l := NewLeitor(pasta, utc)
	agora := time.Date(2026, 10, 17, 17, 0, 0, 0, utc)
	l.agora = func() time.Time { return agora }
	r, err := l.Ler(time.Time{}, Extras{})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Jogadores) != 3 {
		t.Fatalf("jogadores = %+v", r.Jogadores)
	}

	escrever("2026-10-17_17-00_PerkLog.txt", "[17-10-26 17:00:00.000] [1][Novo][1,1,0][Login][Hours Survived: 0].")
	if r, _ = l.Ler(time.Time{}, Extras{}); len(r.Jogadores) != 3 {
		t.Errorf("dentro do minuto devia vir do cache: %d jogadores", len(r.Jogadores))
	}
	agora = agora.Add(validade + time.Second)
	if r, _ = l.Ler(time.Time{}, Extras{}); len(r.Jogadores) != 4 {
		t.Errorf("depois do minuto devia reler: %d jogadores", len(r.Jogadores))
	}
}

func TestLeitorSemPastaDaErro(t *testing.T) {
	if _, err := NewLeitor(filepath.Join(t.TempDir(), "nao-existe"), utc).Ler(time.Time{}, Extras{}); err == nil {
		t.Error("esperava erro sem a pasta de logs")
	}
}

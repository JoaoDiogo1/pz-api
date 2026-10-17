// Package mundo junta, para o painel, o que um amigo precisa saber antes de
// entrar: versão do jogo, mapa, mods (com link da Workshop) e as regras do
// mundo (SandboxVars). Tudo é só leitura de arquivos que o jogo já grava.
//
// Do servertest.ini só três linhas são lidas (Mods, WorkshopItems e Map). O
// arquivo tem senhas (Password, RCONPassword); nenhuma outra linha sai daqui.
package mundo

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Config diz onde estão os arquivos. Só Ini é obrigatório; o SandboxVars,
// quando vazio, é deduzido do Ini (servertest.ini -> servertest_SandboxVars.lua).
type Config struct {
	Ini         string // /home/steam/Zomboid/Server/servertest.ini
	SandboxVars string // /home/steam/Zomboid/Server/servertest_SandboxVars.lua
	Workshop    string // .../steamapps/workshop/content/108600 (nomes dos mods)
	Console     string // server-console.txt (versão do jogo)
}

// Mundo é a resposta de GET /mundo.
type Mundo struct {
	Versao     string   `json:"versao,omitempty"`
	Mapa       []string `json:"mapa"`
	Workshop   []Item   `json:"workshop"`
	ModsSoltos []string `json:"mods_soltos"` // ids ativos sem item da Workshop achado
	Regras     []Regra  `json:"regras"`
	Todas      []Opcao  `json:"todas"`
}

// Item é um item da Workshop que o amigo precisa ter inscrito.
type Item struct {
	ID   string   `json:"id"`
	Nome string   `json:"nome,omitempty"`
	Link string   `json:"link"`
	Mods []string `json:"mods"` // ids de mod ativos que vêm deste item
}

// Regra é uma opção destacada, com rótulo em português.
type Regra struct {
	Grupo     string `json:"grupo"`
	Rotulo    string `json:"rotulo"`
	Texto     string `json:"texto"`
	Descricao string `json:"descricao,omitempty"`
}

// Leitor lê os arquivos e guarda o resultado por um minuto: o painel pode
// pedir à vontade sem varrer a pasta da Workshop a cada clique.
type Leitor struct {
	cfg   Config
	agora func() time.Time

	mu     sync.Mutex
	cache  *Mundo
	quando time.Time
}

const validade = time.Minute

func New(cfg Config) *Leitor {
	if cfg.SandboxVars == "" && cfg.Ini != "" {
		cfg.SandboxVars = strings.TrimSuffix(cfg.Ini, ".ini") + "_SandboxVars.lua"
	}
	return &Leitor{cfg: cfg, agora: time.Now}
}

func (l *Leitor) Ler() (Mundo, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cache != nil && l.agora().Sub(l.quando) < validade {
		return *l.cache, nil
	}
	m, err := l.lerAgora()
	if err != nil {
		return Mundo{}, err
	}
	l.cache, l.quando = &m, l.agora()
	return m, nil
}

func (l *Leitor) lerAgora() (Mundo, error) {
	linhas, err := lerLinhasDoIni(l.cfg.Ini, "Mods", "WorkshopItems", "Map")
	if err != nil {
		return Mundo{}, err
	}
	m := Mundo{Mapa: lista(linhas["Map"], ";"), Regras: []Regra{}, Todas: []Opcao{}}

	ativos := lista(linhas["Mods"], ";")
	m.Workshop, m.ModsSoltos = montarWorkshop(lista(linhas["WorkshopItems"], ";"), ativos, l.cfg.Workshop)

	if f, err := os.Open(l.cfg.SandboxVars); err == nil {
		opcoes, errLer := LerSandbox(f)
		f.Close()
		if errLer != nil {
			return Mundo{}, fmt.Errorf("ler %s: %w", filepath.Base(l.cfg.SandboxVars), errLer)
		}
		m.Todas = opcoes
		m.Regras = destacar(opcoes)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Mundo{}, fmt.Errorf("abrir %s: %w", filepath.Base(l.cfg.SandboxVars), err)
	}

	m.Versao = versaoDoConsole(l.cfg.Console)
	return m, nil
}

// lerLinhasDoIni devolve só as chaves pedidas. As outras linhas nem são guardadas.
func lerLinhasDoIni(caminho string, chaves ...string) (map[string]string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", filepath.Base(caminho), err)
	}
	defer f.Close()
	quero := map[string]bool{}
	for _, c := range chaves {
		quero[c] = true
	}
	achadas := map[string]string{}
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		chave, valor, ok := strings.Cut(s.Text(), "=")
		if ok && quero[strings.TrimSpace(chave)] {
			achadas[strings.TrimSpace(chave)] = strings.TrimSpace(valor)
		}
	}
	return achadas, s.Err()
}

// lista quebra "a;b;;a" em ["a","b"]: sem vazios e sem repetidos, na ordem.
func lista(texto, sep string) []string {
	saida := []string{}
	visto := map[string]bool{}
	for _, p := range strings.Split(texto, sep) {
		p = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p), `\`))
		if p != "" && !visto[p] {
			visto[p] = true
			saida = append(saida, p)
		}
	}
	return saida
}

var (
	soDigitos = regexp.MustCompile(`^\d+$`)
	chaveInfo = regexp.MustCompile(`^\s*(name|id)\s*=\s*(.+?)\s*$`)
)

// montarWorkshop cruza os itens da Workshop com os mods ativos, lendo os
// mod.info de cada item baixado (nome e ids). Pasta ausente não é erro: o
// item sai só com o número e o link.
func montarWorkshop(ids, ativos []string, pasta string) ([]Item, []string) {
	ativo := map[string]bool{}
	for _, a := range ativos {
		ativo[a] = true
	}
	usado := map[string]bool{}
	itens := []Item{}
	for _, id := range ids {
		if !soDigitos.MatchString(id) {
			continue
		}
		item := Item{ID: id, Link: "https://steamcommunity.com/sharedfiles/filedetails/?id=" + id, Mods: []string{}}
		if pasta != "" {
			for _, info := range infosDoItem(filepath.Join(pasta, id)) {
				if item.Nome == "" {
					item.Nome = info.nome
				}
				if ativo[info.id] && !usado[info.id] {
					usado[info.id] = true
					item.Mods = append(item.Mods, info.id)
				}
			}
		}
		itens = append(itens, item)
	}
	soltos := []string{}
	for _, a := range ativos {
		if !usado[a] {
			soltos = append(soltos, a)
		}
	}
	return itens, soltos
}

type infoMod struct{ nome, id string }

// infosDoItem lê mods/*/mod.info e mods/*/*/mod.info (o B42 guarda em
// subpastas como "42" ou "common").
func infosDoItem(pastaItem string) []infoMod {
	var achados []string
	for _, padrao := range []string{"mods/*/mod.info", "mods/*/*/mod.info"} {
		m, _ := filepath.Glob(filepath.Join(pastaItem, padrao))
		achados = append(achados, m...)
	}
	var infos []infoMod
	for _, caminho := range achados {
		f, err := os.Open(caminho)
		if err != nil {
			continue
		}
		var info infoMod
		s := bufio.NewScanner(f)
		for s.Scan() {
			if m := chaveInfo.FindStringSubmatch(s.Text()); m != nil {
				if m[1] == "name" && info.nome == "" {
					info.nome = m[2]
				}
				if m[1] == "id" && info.id == "" {
					info.id = strings.TrimPrefix(m[2], `\`)
				}
			}
		}
		f.Close()
		if info.id != "" || info.nome != "" {
			infos = append(infos, info)
		}
	}
	return infos
}

var (
	versaoRotulada = regexp.MustCompile(`(?i)version(?:Number)?\s*[=:]\s*(4\d\.\d+(?:\.\d+)?)`)
	versaoSolta    = regexp.MustCompile(`\b(4\d\.\d+\.\d+)\b`)
)

// versaoDoConsole procura a versão nas primeiras linhas do server-console.txt
// (o jogo escreve ao subir). Sem arquivo ou sem achar, fica vazio.
func versaoDoConsole(caminho string) string {
	if caminho == "" {
		return ""
	}
	f, err := os.Open(caminho)
	if err != nil {
		return ""
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	solta := ""
	for n := 0; n < 400 && s.Scan(); n++ {
		if m := versaoRotulada.FindStringSubmatch(s.Text()); m != nil {
			return m[1]
		}
		if m := versaoSolta.FindStringSubmatch(s.Text()); m != nil && solta == "" {
			solta = m[1]
		}
	}
	return solta
}

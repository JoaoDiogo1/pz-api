package ranking

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
)

// Leitor junta todos os *PerkLog.txt da pasta Logs (o jogo cria um por
// execução, dentro de pastas por data) e os *_user.txt (entradas e saídas,
// para as medalhas de tempo online). Guarda o que leu por um minuto.
type Leitor struct {
	pasta string
	fuso  *time.Location
	agora func() time.Time

	mu    sync.Mutex
	cache map[int64]cacheRanking // chave: início da temporada (Unix)
}

type cacheRanking struct {
	linhas  []Linha
	sessoes []Sessao
	quando  time.Time
}

const validade = time.Minute

func NewLeitor(pasta string, fuso *time.Location) *Leitor {
	if fuso == nil {
		fuso = time.UTC
	}
	return &Leitor{pasta: pasta, fuso: fuso, agora: time.Now, cache: map[int64]cacheRanking{}}
}

// Ler devolve o ranking das linhas a partir de desde (zero = todas), com os
// extras do banco (medalhas do admin, visuais e pódios).
func (l *Leitor) Ler(desde time.Time, extras Extras) (Ranking, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora := l.agora()
	chave := desde.Unix()
	c, ok := l.cache[chave]
	if !ok || agora.Sub(c.quando) >= validade {
		var err error
		if c, err = l.lerTudo(desde, agora); err != nil {
			return Ranking{}, err
		}
		if len(l.cache) > 20 {
			l.cache = map[int64]cacheRanking{}
		}
		l.cache[chave] = c
	}
	return MontarCompleto(c.linhas, c.sessoes, extras, desde, agora), nil
}

func (l *Leitor) lerTudo(desde, agora time.Time) (cacheRanking, error) {
	perk, err := l.arquivos("PerkLog.txt")
	if err != nil {
		return cacheRanking{}, err
	}
	var linhas []Linha
	for _, caminho := range perk {
		f, err := os.Open(caminho)
		if err != nil {
			return cacheRanking{}, fmt.Errorf("abrir %s: %w", filepath.Base(caminho), err)
		}
		lidas, err := LerPerkLog(f, l.fuso, desde)
		f.Close()
		if err != nil {
			return cacheRanking{}, fmt.Errorf("ler %s: %w", filepath.Base(caminho), err)
		}
		linhas = append(linhas, lidas...)
	}
	// Os arquivos vêm em ordem de nome (= data); dentro de um mesmo segundo a
	// ordem do arquivo é mantida.
	sort.SliceStable(linhas, func(a, b int) bool { return linhas[a].Quando.Before(linhas[b].Quando) })

	// Entradas e saídas: um arquivo por execução do servidor. Quem ficou sem
	// saída fecha no último registro do arquivo; no arquivo atual, agora.
	usuarios, err := l.arquivos("_user.txt")
	if err != nil {
		return cacheRanking{}, err
	}
	var sessoes []Sessao
	for i, caminho := range usuarios {
		f, err := os.Open(caminho)
		if err != nil {
			return cacheRanking{}, fmt.Errorf("abrir %s: %w", filepath.Base(caminho), err)
		}
		eventos, _, err := estatisticas.ParsearLog(f, l.fuso)
		f.Close()
		if err != nil {
			return cacheRanking{}, fmt.Errorf("ler %s: %w", filepath.Base(caminho), err)
		}
		fim := agora
		if i < len(usuarios)-1 {
			fim = time.Time{}
			for _, ev := range eventos {
				if ev.Momento.After(fim) {
					fim = ev.Momento
				}
			}
		}
		sessoes = append(sessoes, SessoesDoLog(eventos, fim)...)
	}
	return cacheRanking{linhas: linhas, sessoes: sessoes, quando: agora}, nil
}

func (l *Leitor) arquivos(sufixo string) ([]string, error) {
	var lista []string
	err := filepath.WalkDir(l.pasta, func(caminho string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), sufixo) {
			lista = append(lista, caminho)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("procurar %s em %s: %w", sufixo, l.pasta, err)
	}
	sort.Strings(lista)
	return lista, nil
}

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
)

// Leitor junta todos os *PerkLog.txt da pasta Logs (o jogo cria um por
// execução, dentro de pastas por data) e guarda o ranking por um minuto.
type Leitor struct {
	pasta string
	fuso  *time.Location
	agora func() time.Time

	mu    sync.Mutex
	cache map[int64]cacheRanking // chave: início da temporada (Unix)
}

type cacheRanking struct {
	r      Ranking
	quando time.Time
}

const validade = time.Minute

func NewLeitor(pasta string, fuso *time.Location) *Leitor {
	if fuso == nil {
		fuso = time.UTC
	}
	return &Leitor{pasta: pasta, fuso: fuso, agora: time.Now, cache: map[int64]cacheRanking{}}
}

// Ler devolve o ranking das linhas a partir de desde (zero = todas).
func (l *Leitor) Ler(desde time.Time) (Ranking, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	chave := desde.Unix()
	if c, ok := l.cache[chave]; ok && l.agora().Sub(c.quando) < validade {
		return c.r, nil
	}
	arquivos, err := l.arquivos()
	if err != nil {
		return Ranking{}, err
	}
	var linhas []Linha
	for _, caminho := range arquivos {
		f, err := os.Open(caminho)
		if err != nil {
			return Ranking{}, fmt.Errorf("abrir %s: %w", filepath.Base(caminho), err)
		}
		lidas, err := LerPerkLog(f, l.fuso, desde)
		f.Close()
		if err != nil {
			return Ranking{}, fmt.Errorf("ler %s: %w", filepath.Base(caminho), err)
		}
		linhas = append(linhas, lidas...)
	}
	// Os arquivos vêm em ordem de nome (= data); dentro de um mesmo segundo a
	// ordem do arquivo é mantida.
	sort.SliceStable(linhas, func(a, b int) bool { return linhas[a].Quando.Before(linhas[b].Quando) })

	agora := l.agora()
	r := Montar(linhas, desde, agora)
	if len(l.cache) > 20 {
		l.cache = map[int64]cacheRanking{}
	}
	l.cache[chave] = cacheRanking{r: r, quando: agora}
	return r, nil
}

func (l *Leitor) arquivos() ([]string, error) {
	var lista []string
	err := filepath.WalkDir(l.pasta, func(caminho string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), "PerkLog.txt") {
			lista = append(lista, caminho)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("procurar PerkLog em %s: %w", l.pasta, err)
	}
	sort.Strings(lista)
	return lista, nil
}

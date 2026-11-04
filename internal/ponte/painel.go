package ponte

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JoaoDiogo1/pz-api/internal/ranking"
)

// ArquivoPainel é o recado da pz-api para o mod: a tag de cada jogador e as
// medalhas novas para anunciar no jogo. Fica na mesma pasta dos outros
// (Zomboid/Lua), e o carteiro (servidor do jogo) lê a cada 30 s.
//
// Uma linha por item, campos separados por "|", só ASCII (sem acento):
//
//	V|1|<gerado em, ms>
//	T|<jogador>|<tag>|<r>|<g>|<b>|<ícone>
//	A|<id>|<jogador>|<texto>|<r>|<g>|<b>|<chat 0/1>|<ícone>|<rótulo>|<força 1-4>|<pontos>
//
// O ícone é o nome de um ícone em pixel art do mod (ranking.PixelDoEmoji).
const ArquivoPainel = "pzapi_painel.txt"

// Quanto tempo um aviso fica no arquivo. O mod anuncia cada id uma vez só;
// quem não estava online nesse tempo não recebe o aviso no jogo.
const duracaoAviso = 30 * time.Minute

// Máximo de letras da tag e do texto do aviso.
const maxTextoJogo = 32

// coresRGB: a paleta do painel (ranking.CoresPermitidas) em RGB de 0 a 1.
var coresRGB = map[string][3]float64{
	"branco":   {0.95, 0.95, 0.95},
	"verde":    {0.29, 0.87, 0.50},
	"azul":     {0.38, 0.65, 0.98},
	"ciano":    {0.13, 0.83, 0.93},
	"roxo":     {0.75, 0.52, 0.99},
	"rosa":     {0.96, 0.45, 0.71},
	"amarelo":  {0.98, 0.80, 0.08},
	"laranja":  {0.98, 0.57, 0.24},
	"vermelho": {0.94, 0.27, 0.27},
	"cinza":    {0.62, 0.64, 0.68},
}

func rgb(cor string) [3]float64 {
	if c, ok := coresRGB[cor]; ok {
		return c
	}
	return coresRGB["branco"]
}

type aviso struct {
	id, jogador, texto, cor, pixel, rotulo string
	chat                                   bool
	forca, pontos                          int
	quando                                 time.Time
}

// Painel monta o conteúdo de ArquivoPainel. Guarda o que cada jogador já
// tinha para perceber o que é novo: no primeiro cálculo só aprende (assim
// ligar a API não anuncia tudo de novo).
type Painel struct {
	mu         sync.Mutex
	iniciado   bool
	conhecidos map[string]bool
	avisos     []aviso
}

func NewPainel() *Painel {
	return &Painel{conhecidos: map[string]bool{}}
}

// Montar devolve o conteúdo do arquivo. escolhas: nome do jogador em
// minúsculas → tag escolhida no painel (ranking.TagAutomatica se não houver).
func (p *Painel) Montar(rk ranking.Ranking, escolhas map[string]string, agora time.Time) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()

	temporada := ""
	if rk.Desde != nil {
		temporada = rk.Desde.UTC().Format(time.RFC3339)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "V|1|%d\n", agora.UnixMilli())

	jogadores := append([]ranking.Jogador(nil), rk.Jogadores...)
	sort.SliceStable(jogadores, func(a, c int) bool { return strings.ToLower(jogadores[a].Nome) < strings.ToLower(jogadores[c].Nome) })
	for _, j := range jogadores {
		nome := TextoDoJogo(j.Nome, 40)
		if nome == "" {
			continue
		}
		if tag, ok := ranking.TagDoJogador(j, escolhas[strings.ToLower(j.Nome)]); ok {
			if texto := TextoDoJogo(tag.Texto, maxTextoJogo); texto != "" {
				c := rgb(tag.Cor)
				fmt.Fprintf(&b, "T|%s|%s|%.2f|%.2f|%.2f|%s\n", nome, texto, c[0], c[1], c[2], tag.Pixel)
			}
		}
		for _, x := range ranking.ConquistadosDe(j) {
			chave := temporada + "|" + strings.ToLower(j.Nome) + "|" + x.Chave
			if p.conhecidos[chave] {
				continue
			}
			p.conhecidos[chave] = true
			if !p.iniciado {
				continue
			}
			soma := sha1.Sum([]byte(chave))
			p.avisos = append(p.avisos, aviso{id: hex.EncodeToString(soma[:6]), jogador: nome, texto: x.Texto, cor: x.Cor, chat: x.Chat,
				pixel: x.Pixel, rotulo: TextoDoJogo(x.Rotulo, 20), forca: x.Forca, pontos: x.Pontos, quando: agora})
		}
	}
	p.iniciado = true

	vivos := p.avisos[:0]
	for _, a := range p.avisos {
		if agora.Sub(a.quando) <= duracaoAviso {
			vivos = append(vivos, a)
		}
	}
	p.avisos = vivos
	for _, a := range p.avisos {
		texto := TextoDoJogo(a.texto, maxTextoJogo)
		if texto == "" {
			continue
		}
		c := rgb(a.cor)
		chat := 0
		if a.chat {
			chat = 1
		}
		fmt.Fprintf(&b, "A|%s|%s|%s|%.2f|%.2f|%.2f|%d|%s|%s|%d|%d\n", a.id, a.jogador, texto, c[0], c[1], c[2], chat, a.pixel, a.rotulo, a.forca, a.pontos)
	}
	return []byte(b.String())
}

// acentos: as letras do português sem acento (a fonte e os arquivos do jogo
// lidam mal com acento; emoji o jogo não desenha).
var acentos = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"ç", "c", "Ç", "C", "ñ", "n", "Ñ", "N", "|", "/",
)

// TextoDoJogo deixa um texto pronto para o arquivo: sem acento, só ASCII
// visível, sem "|", espaços simples e no máximo max letras.
func TextoDoJogo(s string, max int) string {
	s = acentos.Replace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteRune(' ')
		}
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	if len(s) > max {
		s = strings.TrimSpace(s[:max])
	}
	return s
}

// GravarPainel troca o arquivo de uma vez (grava ao lado e renomeia), para o
// jogo nunca ler um arquivo pela metade. Fica legível para o jogo (0644).
func GravarPainel(pasta string, conteudo []byte) error {
	tmp, err := os.CreateTemp(pasta, ".pzapi_painel-*.tmp")
	if err != nil {
		return fmt.Errorf("gravar painel do jogo: %w", err)
	}
	nome := tmp.Name()
	defer os.Remove(nome) // depois do rename não existe mais; em erro, limpa
	if _, err := tmp.Write(conteudo); err != nil {
		tmp.Close()
		return fmt.Errorf("gravar painel do jogo: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("gravar painel do jogo: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("gravar painel do jogo: %w", err)
	}
	if err := os.Rename(nome, filepath.Join(pasta, ArquivoPainel)); err != nil {
		return fmt.Errorf("gravar painel do jogo: %w", err)
	}
	return nil
}

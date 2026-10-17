package mundo

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Opcao é uma linha "Chave = valor," do SandboxVars, com o que os comentários
// logo acima dela explicam. O próprio jogo escreve esses comentários no idioma
// do servidor, incluindo a tabela "-- 1 = Corredores", "-- 2 = ..." das opções
// numeradas. Por isso o texto do valor sai do arquivo, e não de uma tabela
// nossa que poderia ficar desatualizada a cada versão do jogo.
type Opcao struct {
	Chave     string            `json:"chave"`               // "ZombieLore.Speed"
	Valor     string            `json:"valor"`               // "4"
	Texto     string            `json:"texto"`               // "Aleatório" (ou o próprio valor)
	Descricao string            `json:"descricao,omitempty"` // primeira frase dos comentários
	escolhas  map[string]string // "4" -> "Aleatório"
}

var (
	linhaGrupo   = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*\{\s*$`)
	linhaValor   = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*?)\s*,?\s*$`)
	linhaEscolha = regexp.MustCompile(`^(-?\d+)\s*=\s*(.+)$`)
	// Cauda "Padrão = Normal", "Mín.: 0 Máx.: 4 Padrão: 1" (ou em inglês
	// "Default = ...", "Min: ... Max: ... Default: ...") sai da descrição.
	caudaPadrao = regexp.MustCompile(`(?i)\s*(Padrão|Default|Mín\.?|Min\.?)\s*[:=].*$`)
)

// LerSandbox lê o arquivo <servidor>_SandboxVars.lua. Não é um leitor de Lua
// completo, e não precisa ser: o arquivo é gerado pelo jogo num formato fixo,
// uma chave por linha, grupos abertos com "Nome = {" e fechados com "},".
func LerSandbox(r io.Reader) ([]Opcao, error) {
	var (
		opcoes      []Opcao
		grupos      []string
		comentarios []string
		profundo    int
	)
	linhas := bufio.NewScanner(r)
	linhas.Buffer(make([]byte, 64*1024), 1024*1024)
	for linhas.Scan() {
		linha := strings.TrimSpace(linhas.Text())
		switch {
		case linha == "":
		case strings.HasPrefix(linha, "--"):
			comentarios = append(comentarios, strings.TrimSpace(strings.TrimPrefix(linha, "--")))
		case linhaGrupo.MatchString(linha):
			// O primeiro nível ("SandboxVars = {") é a raiz e não entra no nome.
			if profundo > 0 {
				grupos = append(grupos, linhaGrupo.FindStringSubmatch(linha)[1])
			}
			profundo++
			comentarios = nil
		case strings.HasPrefix(linha, "}"):
			if profundo > 1 && len(grupos) > 0 {
				grupos = grupos[:len(grupos)-1]
			}
			if profundo > 0 {
				profundo--
			}
			comentarios = nil
		case linhaValor.MatchString(linha):
			m := linhaValor.FindStringSubmatch(linha)
			chave := strings.Join(append(append([]string{}, grupos...), m[1]), ".")
			opcoes = append(opcoes, montarOpcao(chave, m[2], comentarios))
			comentarios = nil
		default:
			comentarios = nil
		}
	}
	return opcoes, linhas.Err()
}

func montarOpcao(chave, bruto string, comentarios []string) Opcao {
	valor := bruto
	if len(valor) >= 2 && strings.HasPrefix(valor, `"`) && strings.HasSuffix(valor, `"`) {
		valor = valor[1 : len(valor)-1]
	}
	o := Opcao{Chave: chave, Valor: valor, escolhas: map[string]string{}}
	for _, c := range comentarios {
		if m := linhaEscolha.FindStringSubmatch(c); m != nil {
			o.escolhas[m[1]] = strings.TrimSpace(m[2])
			continue
		}
		if o.Descricao == "" {
			o.Descricao = strings.TrimSpace(caudaPadrao.ReplaceAllString(c, ""))
		}
	}
	o.Texto = textoDoValor(valor, o.escolhas)
	return o
}

// textoDoValor traduz o valor: escolha numerada pelo comentário, sim/não para
// booleanos, vírgula decimal para números. O resto passa como está.
func textoDoValor(valor string, escolhas map[string]string) string {
	if t, ok := escolhas[valor]; ok {
		return t
	}
	switch valor {
	case "true":
		return "Sim"
	case "false":
		return "Não"
	}
	if strings.Contains(valor, ".") {
		if n, err := strconv.ParseFloat(valor, 64); err == nil {
			return numero(n)
		}
	}
	return valor
}

// numero escreve 0.65 como "0,65" e 1.0 como "1".
func numero(n float64) string {
	return strings.Replace(strconv.FormatFloat(n, 'f', -1, 64), ".", ",", 1)
}

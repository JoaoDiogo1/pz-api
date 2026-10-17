// Package diagnostico roda, a pedido do admin, uma lista FIXA de comandos só
// de leitura na máquina do jogo (pelo mesmo SSM que liga e desliga o jogo) e
// devolve a saída com os dados sensíveis mascarados.
//
// Não existe campo para digitar comando: o painel escolhe um item da lista
// pelo id, e o texto do comando nunca vem do navegador. É um controle remoto
// com botões, não um teclado.
package diagnostico

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Executor roda um comando na máquina do jogo (o adaptador SSM da API).
type Executor interface {
	Executar(ctx context.Context, comando string) (string, error)
}

// Comando é um item do menu de diagnóstico.
type Comando struct {
	ID        string `json:"id"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Exibido   string `json:"exibido"` // o que o painel mostra depois do "$"
	comando   string // o que roda de verdade (fixo, aqui no código)
}

// Resultado é a saída de um comando já mascarada.
type Resultado struct {
	Comando
	Saida     string    `json:"saida"`
	Erro      string    `json:"erro,omitempty"`
	Executado time.Time `json:"executado_em"`
}

// ErrComandoDesconhecido: o id pedido não está na lista.
var ErrComandoDesconhecido = errors.New("comando de diagnóstico desconhecido")

const (
	marcadorBackupOK = "Backup concluido com sucesso"
	logBackup        = "/var/log/pz-backup.log"
	limiteSaida      = 64 << 10 // 64 KB: mais que isso é cortado do começo
	prazoComando     = 45 * time.Second
)

// Lista é o menu, na ordem em que aparece no painel. Todos só leem.
var Lista = []Comando{
	{
		ID: "servico", Nome: "Serviço do jogo", Descricao: "estado do zomboid.service",
		Exibido: "systemctl status zomboid.service",
		comando: "systemctl status zomboid.service --no-pager -n 0 || true",
	},
	{
		ID: "jogo", Nome: "Log do jogo", Descricao: "últimas 60 linhas",
		Exibido: "journalctl -u zomboid.service -n 60",
		comando: "journalctl -u zomboid.service -n 60 --no-pager -o short-iso",
	},
	{
		ID: "api", Nome: "Log da API", Descricao: "últimas 60 linhas",
		Exibido: "journalctl -u pz-api.service -n 60",
		comando: "journalctl -u pz-api.service -n 60 --no-pager -o short-iso",
	},
	{
		ID: "pronto", Nome: "Jogo pronto?", Descricao: "as duas provas no log",
		Exibido: "journalctl (desde o último início) | grep -c \"SERVER STARTED\" e \"LuaNet [DONE]\"",
		comando: `desde="$(systemctl show -p ActiveEnterTimestamp --value zomboid.service)"; ` +
			`echo "serviço ativo desde: ${desde:-nunca}"; ` +
			`echo "SERVER STARTED: $(journalctl -u zomboid.service --since "$desde" --no-pager 2>/dev/null | grep -cF 'SERVER STARTED')"; ` +
			`echo "LuaNet [DONE]:  $(journalctl -u zomboid.service --since "$desde" --no-pager 2>/dev/null | grep -cF 'LuaNet: Initialization [DONE]')"`,
	},
	{
		ID: "backup", Nome: "Log do backup", Descricao: "últimas linhas e total",
		Exibido: "tail -n 8 " + logBackup,
		comando: "tail -n 8 " + logBackup + "; echo; echo \"backups com sucesso no log: $(grep -cF '" + marcadorBackupOK + "' " + logBackup + ")\"",
	},
	{
		ID: "portas", Nome: "Portas", Descricao: "8080, 27015, 16261 e 16262",
		Exibido: "ss -ltnup (só as portas do painel e do jogo)",
		comando: "ss -ltnup | head -n 1; ss -ltnup | grep -E ':(8080|27015|16261|16262)[[:space:]]' || echo 'nenhuma dessas portas aberta'",
	},
	{
		ID: "firewall", Nome: "Firewall", Descricao: "regras do ufw",
		Exibido: "ufw status numbered",
		comando: "ufw status numbered",
	},
	{
		ID: "recursos", Nome: "Disco e memória", Descricao: "df e free",
		Exibido: "df -h / && free -h",
		comando: "df -h / && echo && free -h",
	},
}

// Buscar acha o comando pelo id.
func Buscar(id string) (Comando, bool) {
	for _, c := range Lista {
		if c.ID == id {
			return c, true
		}
	}
	return Comando{}, false
}

// Rodar executa o comando de id dado e mascara a saída. Erro do comando não
// vira erro da função: vai no campo Erro, junto com a saída parcial, porque
// "o ufw respondeu erro" também é um diagnóstico.
func Rodar(ctx context.Context, e Executor, id string, agora time.Time) (Resultado, error) {
	c, ok := Buscar(id)
	if !ok {
		return Resultado{}, ErrComandoDesconhecido
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoComando)
	defer cancelar()

	saida, err := e.Executar(ctx, c.comando)
	r := Resultado{Comando: c, Saida: Mascarar(cortar(saida)), Executado: agora}
	if err != nil {
		r.Erro = Mascarar(err.Error())
	}
	if strings.TrimSpace(r.Saida) == "" && r.Erro == "" {
		r.Saida = "(sem saída)"
	}
	return r, nil
}

func cortar(s string) string {
	if len(s) <= limiteSaida {
		return s
	}
	resto := s[len(s)-limiteSaida:]
	if i := strings.IndexByte(resto, '\n'); i >= 0 {
		resto = resto[i+1:]
	}
	return fmt.Sprintf("(saída grande: mostrando só o final)\n%s", resto)
}

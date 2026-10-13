package rcon

import (
	"context"
	"fmt"
	"net"

	gorcon "github.com/gorcon/rcon"
)

// comandoJogadores é o comando do console do jogo que lista quem está online.
const comandoJogadores = "players"

// Cliente fala com o RCON do servidor de jogo. A cada consulta abre uma
// conexão nova e a fecha em seguida: o laço do coletor roda a cada poucos
// segundos, então não vale a pena manter uma conexão aberta e tratar quedas.
type Cliente struct {
	endereco string // "host:porta"
	senha    string
}

// NewCliente cria um cliente. A senha vem de variável de ambiente, nunca do código.
func NewCliente(endereco, senha string) *Cliente {
	return &Cliente{endereco: endereco, senha: senha}
}

// String e GoString existem para a senha nunca aparecer por acidente em log:
// sem elas, fmt.Printf("%+v", cliente) imprimiria todos os campos.
func (c *Cliente) String() string   { return "rcon.Cliente{" + c.endereco + "}" }
func (c *Cliente) GoString() string { return c.String() }

// ListarJogadores consulta o servidor e devolve os nomes dos jogadores online.
// Implementa presenca.ConsultorJogadores.
func (c *Cliente) ListarJogadores(ctx context.Context) ([]string, error) {
	saida, err := c.executar(ctx, comandoJogadores)
	if err != nil {
		return nil, fmt.Errorf("rcon: listar jogadores: %w", err)
	}
	return ParsearJogadores(saida)
}

// executar abre a conexão, autentica, roda o comando e fecha.
func (c *Cliente) executar(ctx context.Context, comando string) (string, error) {
	var discador net.Dialer
	conexao, err := discador.DialContext(ctx, "tcp", c.endereco)
	if err != nil {
		return "", preferirErroDoContexto(ctx, err)
	}
	defer conexao.Close()

	// A biblioteca não conhece context. Quando ele termina (cancelado ou prazo
	// vencido), fechamos a conexão para destravar qualquer leitura em andamento.
	parar := context.AfterFunc(ctx, func() { _ = conexao.Close() })
	defer parar()

	cliente, err := gorcon.Open(conexao, c.senha)
	if err != nil {
		return "", preferirErroDoContexto(ctx, err)
	}

	saida, err := cliente.Execute(comando)
	if err != nil {
		return "", preferirErroDoContexto(ctx, err)
	}
	return saida, nil
}

// preferirErroDoContexto troca o erro de rede pelo do contexto quando foi o
// contexto que terminou: o erro de rede, nesse caso, é só consequência de a
// conexão ter sido fechada por nós.
func preferirErroDoContexto(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return err
}

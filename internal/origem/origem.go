// Package origem garante que os pedidos vieram do NOSSO CloudFront.
//
// O grupo de segurança libera a porta da API para a lista de endereços do
// CloudFront, mas essa lista é de todo o CloudFront: qualquer pessoa pode
// criar uma distribuição própria apontando para a nossa máquina. Por isso o
// nosso CloudFront acrescenta um cabeçalho com um valor secreto em todo
// pedido, e a API (e o porteiro) recusam quem não o traz. É como a senha
// combinada entre o porteiro do prédio e o morador.
package origem

import (
	"crypto/subtle"
	"net"
	"net/http"
)

// Cabecalho é o nome do cabeçalho que o CloudFront acrescenta (cloudfront.tf).
const Cabecalho = "X-Pz-Origem"

// TamanhoMinimo do segredo: menos que isso é configuração errada.
const TamanhoMinimo = 32

// Exigir deixa passar só os pedidos com o segredo certo no cabeçalho. Com o
// segredo vazio não confere nada (desenvolvimento local, sem CloudFront).
// Pedidos da própria máquina (127.0.0.1 ou ::1) passam sem o cabeçalho, para
// o diagnóstico com curl dentro do servidor continuar funcionando.
func Exigir(segredo string, proximo http.Handler) http.Handler {
	if segredo == "" {
		return proximo
	}
	esperado := []byte(segredo)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recebido := []byte(r.Header.Get(Cabecalho))
		if subtle.ConstantTimeCompare(recebido, esperado) != 1 && !daPropriaMaquina(r) {
			http.Error(w, "acesso direto não permitido: use o endereço do painel", http.StatusForbidden)
			return
		}
		r.Header.Del(Cabecalho) // o segredo não segue para o resto do código
		proximo.ServeHTTP(w, r)
	})
}

func daPropriaMaquina(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

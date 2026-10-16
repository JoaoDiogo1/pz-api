// Package limite freia quem tenta adivinhar senhas: conta as tentativas
// erradas de cada IP numa janela de tempo e, passado o máximo, recusa novas
// tentativas até a janela acabar. Fica tudo na memória do processo: reiniciar
// zera a contagem, o que é aceitável para um painel de um grupo de amigos.
package limite

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// maxChaves limita a memória usada: com mais IPs que isso ao mesmo tempo, os
// vencidos são apagados; se ainda assim não couber, a contagem recomeça.
const maxChaves = 10000

// Limitador conta tentativas erradas por chave (o IP de quem tenta).
type Limitador struct {
	mu        sync.Mutex
	maximo    int
	janela    time.Duration
	agora     func() time.Time
	registros map[string]*registro
}

type registro struct {
	falhas int
	inicio time.Time // primeira falha da janela atual
}

// New cria um limitador que aceita até maximo tentativas erradas por chave a
// cada janela. A janela começa na primeira tentativa errada.
func New(maximo int, janela time.Duration) *Limitador {
	return &Limitador{maximo: maximo, janela: janela, agora: time.Now, registros: map[string]*registro{}}
}

// Bloqueado diz se a chave já errou demais e quanto falta para liberar.
func (l *Limitador) Bloqueado(chave string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	reg := l.registros[chave]
	if reg == nil {
		return false, 0
	}
	falta := l.janela - l.agora().Sub(reg.inicio)
	if falta <= 0 {
		delete(l.registros, chave)
		return false, 0
	}
	if reg.falhas >= l.maximo {
		return true, falta
	}
	return false, 0
}

// Falhou registra uma tentativa errada da chave.
func (l *Limitador) Falhou(chave string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	agora := l.agora()
	reg := l.registros[chave]
	if reg == nil || agora.Sub(reg.inicio) >= l.janela {
		if len(l.registros) >= maxChaves {
			l.apagarVencidos(agora)
		}
		if len(l.registros) >= maxChaves {
			l.registros = map[string]*registro{}
		}
		reg = &registro{inicio: agora}
		l.registros[chave] = reg
	}
	reg.falhas++
}

// Acertou zera a contagem da chave: quem acertou a senha não é um chute.
func (l *Limitador) Acertou(chave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.registros, chave)
}

func (l *Limitador) apagarVencidos(agora time.Time) {
	for chave, reg := range l.registros {
		if agora.Sub(reg.inicio) >= l.janela {
			delete(l.registros, chave)
		}
	}
}

// IPDoCliente descobre o IP de quem fez o pedido.
//
// Atrás do CloudFront, o RemoteAddr é o do CloudFront, não o do visitante.
// Com confiarCloudFront ligado (só quando o cabeçalho secreto garante que o
// pedido veio do NOSSO CloudFront), usa, nesta ordem:
//   - CloudFront-Viewer-Address ("ip:porta"), que o CloudFront preenche;
//   - o ÚLTIMO item do X-Forwarded-For: o CloudFront acrescenta o IP real no
//     fim, e o começo da lista pode ter sido inventado pelo visitante.
//
// Sem confiar (ou sem esses cabeçalhos), usa o RemoteAddr.
func IPDoCliente(r *http.Request, confiarCloudFront bool) string {
	if confiarCloudFront {
		if v := strings.TrimSpace(r.Header.Get("CloudFront-Viewer-Address")); v != "" {
			if i := strings.LastIndex(v, ":"); i > 0 {
				if ip := strings.Trim(v[:i], "[]"); net.ParseIP(ip) != nil {
					return ip
				}
			}
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			partes := strings.Split(xff, ",")
			if ip := strings.TrimSpace(partes[len(partes)-1]); net.ParseIP(ip) != nil {
				return ip
			}
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// Chave transforma o IP na chave da contagem. IPv4 conta sozinho; IPv6 conta
// pelo bloco /64, porque uma única casa costuma receber um /64 inteiro (sem
// isso, trocar de endereço dentro do bloco zeraria a contagem).
func Chave(ip string) string {
	p := net.ParseIP(ip)
	if p == nil || p.To4() != nil {
		return ip
	}
	return p.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

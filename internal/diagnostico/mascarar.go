package diagnostico

import (
	"net"
	"regexp"
)

var (
	// IPv4: os de fora (jogadores, a própria máquina na internet) viram
	// IP-OCULTO; os locais (127.x, 0.0.0.0, redes privadas) ficam, porque
	// ajudam no diagnóstico e não identificam ninguém.
	reIPv4 = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	// IPv6 com pelo menos 3 grupos (horários como 18:58:15 têm só 2).
	reIPv6 = regexp.MustCompile(`\b(?:[0-9a-fA-F]{1,4}:){2,7}(?::|[0-9a-fA-F]{1,4})(?:[0-9a-fA-F:]*)\b`)
	// IDs da AWS (instância, grupo de segurança, disco, rede...).
	reIDAWS = regexp.MustCompile(`\b(?:i|sg|vol|eni|subnet|vpc|ami|snap)-[0-9a-f]{8,17}\b`)
	// Número da conta (12 dígitos) e IDs longos, como o Steam ID (17).
	reNumeroLongo = regexp.MustCompile(`\b\d{12,}\b`)
	// Nome DNS interno/externo da AWS, que carrega o IP.
	reDNSAWS = regexp.MustCompile(`\b(?:ip|ec2)-\d{1,3}-\d{1,3}-\d{1,3}-\d{1,3}[\w.-]*`)
)

// Mascarar esconde da saída o que não deve aparecer no navegador.
func Mascarar(s string) string {
	s = reDNSAWS.ReplaceAllString(s, "HOST-OCULTO")
	s = reIDAWS.ReplaceAllStringFunc(s, func(m string) string {
		for i := 0; i < len(m); i++ {
			if m[i] == '-' {
				return m[:i+1] + "OCULTO"
			}
		}
		return "OCULTO"
	})
	s = reIPv4.ReplaceAllStringFunc(s, func(m string) string {
		ip := net.ParseIP(m)
		if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsPrivate() {
			return m
		}
		return "IP-OCULTO"
	})
	s = reIPv6.ReplaceAllStringFunc(s, func(m string) string {
		ip := net.ParseIP(m)
		if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() {
			return m
		}
		return "IP-OCULTO"
	})
	s = reNumeroLongo.ReplaceAllString(s, "NUMERO-OCULTO")
	return s
}

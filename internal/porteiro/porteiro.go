// Package porteiro é a "campainha" do servidor: uma página pequena que aparece
// quando a máquina do jogo está desligada e deixa só o admin ligá-la, com a
// senha de admin. Não guarda estado nenhum: cada pedido pergunta à AWS como a
// máquina está. Na AWS roda como função Lambda, atrás do CloudFront.
package porteiro

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/JoaoDiogo1/pz-api/internal/limite"
	"github.com/JoaoDiogo1/pz-api/internal/origem"
)

// fundos: a cena da cidade em pixel art (animada e parada), embutida no
// binário, porque com a máquina desligada não existe outro lugar para buscá-la.
// cidade.* é a clássica (reserva, sem JavaScript); hora-*.* são as do horário
// do dia, escolhidas pelo navegador (horário de quem abre a página).
//
//go:embed fundos/cidade.gif fundos/cidade.png fundos/hora-*.gif fundos/hora-*.png
var fundos embed.FS

// arquivoDeHora: só os nomes das cenas do horário, nada além disso.
var arquivoDeHora = regexp.MustCompile(`^hora-(neve|amanhecer|chuva|calor|sol|tempestade|noite)\.(gif|png)$`)

// limiteCorpo: o formulário só tem a senha; mais que isso é recusado.
const limiteCorpo = 1 << 10

// Limite de senhas erradas por IP. A Lambda pode rodar em mais de uma cópia ao
// mesmo tempo e cada uma conta separado: é um freio, não um muro. O muro é a
// senha longa (o gerar-hash exige 12 caracteres) com bcrypt.
const (
	tentativasSenha = 5
	janelaSenha     = 15 * time.Minute
)

// Instancia é o que o porteiro precisa da máquina do jogo. O adaptador EC2 da
// API e a instância do modo demonstração já têm esses dois métodos.
type Instancia interface {
	EstadoDaInstancia(ctx context.Context) (string, error)
	Ligar(ctx context.Context) error
}

// Porteiro atende a página e o botão Ligar.
type Porteiro struct {
	instancia  Instancia
	hashSenha  []byte
	esperaErro time.Duration // pausa depois de senha errada, para frear chutes
	limite     *limite.Limitador
	segredo    string // cabeçalho secreto do CloudFront; vazio = não confere
}

// Opcao ajusta o porteiro na hora de criá-lo.
type Opcao func(*Porteiro)

// ComSegredoOrigem liga a conferência do cabeçalho secreto do CloudFront: o
// endereço direto da Lambda (Function URL) passa a responder 403.
func ComSegredoOrigem(segredo string) Opcao {
	return func(p *Porteiro) { p.segredo = segredo }
}

// ComLimite troca o limite de senhas erradas (os testes usam).
func ComLimite(l *limite.Limitador) Opcao {
	return func(p *Porteiro) { p.limite = l }
}

// New confere o hash (bcrypt) da senha de admin e cria o porteiro.
func New(i Instancia, hashSenha []byte, opcoes ...Opcao) (*Porteiro, error) {
	if _, err := bcrypt.Cost(hashSenha); err != nil {
		return nil, fmt.Errorf("hash da senha de admin inválido (gere com: go run ./cmd/porteiro gerar-hash): %w", err)
	}
	p := &Porteiro{
		instancia:  i,
		hashSenha:  hashSenha,
		esperaErro: time.Second,
		limite:     limite.New(tentativasSenha, janelaSenha),
	}
	for _, aplicar := range opcoes {
		aplicar(p)
	}
	return p, nil
}

// Rotas: qualquer GET mostra a página (o CloudFront manda para cá qualquer
// endereço quando a máquina está fora do ar); o POST liga.
func (p *Porteiro) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /porteiro/ligar", p.ligar)
	mux.HandleFunc("GET /porteiro/fundo.gif", servirFundo("fundos/cidade.gif", "image/gif"))
	mux.HandleFunc("GET /porteiro/fundo.png", servirFundo("fundos/cidade.png", "image/png"))
	mux.HandleFunc("GET /porteiro/fundos/{arquivo}", servirFundoDaHora)
	mux.HandleFunc("GET /", p.pagina)
	return origem.Exigir(p.segredo, mux)
}

// tela é o que o modelo HTML mostra.
type tela struct {
	Titulo     string
	Texto      string
	Erro       string
	Formulario bool
	Atualizar  int // segundos para recarregar sozinha; 0 = não recarrega
}

// climas: as cenas do horário, na ordem do dia (a escolha fica no navegador).
var climas = []string{"neve", "amanhecer", "chuva", "calor", "sol", "tempestade", "noite"}

// Climas deixa o modelo HTML montar uma regra de CSS por cena.
func (tela) Climas() []string { return climas }

// telaDoEstado traduz o estado da AWS na tela certa.
func telaDoEstado(estado string) tela {
	switch estado {
	case "stopped":
		return tela{Titulo: "Servidor desligado", Texto: "Digite a senha de admin para ligar.", Formulario: true}
	case "pending", "running":
		return tela{Titulo: "Ligando o servidor", Texto: "A máquina está subindo. O painel abre sozinho em 1 a 2 minutos.", Atualizar: 15}
	case "stopping", "shutting-down":
		return tela{Titulo: "Desligando", Texto: "O backup do mundo termina antes de a máquina apagar. Dá para ligar de novo em alguns minutos.", Atualizar: 30}
	default:
		return tela{Titulo: "Estado inesperado", Texto: "A máquina está em \"" + estado + "\". Tente de novo em alguns minutos.", Atualizar: 30}
	}
}

func (p *Porteiro) pagina(w http.ResponseWriter, r *http.Request) {
	estado, err := p.instancia.EstadoDaInstancia(r.Context())
	if err != nil {
		log.Printf("porteiro: consultar a máquina: %v", err)
		p.mostrar(w, http.StatusServiceUnavailable, tela{Titulo: "Sem resposta da AWS", Texto: "Não foi possível consultar a máquina agora. Tente de novo em instantes.", Atualizar: 30})
		return
	}
	p.mostrar(w, http.StatusOK, telaDoEstado(estado))
}

func (p *Porteiro) ligar(w http.ResponseWriter, r *http.Request) {
	ip := limite.IPDoCliente(r, p.segredo != "")
	chave := limite.Chave(ip)
	if bloqueado, falta := p.limite.Bloqueado(chave); bloqueado {
		minutos := int((falta + time.Minute - 1) / time.Minute)
		w.Header().Set("Retry-After", strconv.Itoa(int((falta+time.Second-1)/time.Second)))
		t := telaDoEstado("stopped")
		t.Erro = fmt.Sprintf("Muitas tentativas erradas. Tente de novo em %d min.", minutos)
		p.mostrar(w, http.StatusTooManyRequests, t)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}

	err := bcrypt.CompareHashAndPassword(p.hashSenha, []byte(r.PostFormValue("senha")))
	if err != nil {
		p.limite.Falhou(chave)
		if bloqueado, _ := p.limite.Bloqueado(chave); bloqueado {
			log.Printf("porteiro: %s bloqueado por %s depois de %d senhas erradas", ip, janelaSenha, tentativasSenha)
		}
		select { // a pausa freia quem tenta adivinhar a senha
		case <-time.After(p.esperaErro):
		case <-r.Context().Done():
			return
		}
		t := telaDoEstado("stopped")
		t.Erro = "Senha incorreta."
		p.mostrar(w, http.StatusUnauthorized, t)
		return
	}
	p.limite.Acertou(chave)

	estado, err := p.instancia.EstadoDaInstancia(r.Context())
	if err != nil {
		log.Printf("porteiro: consultar a máquina antes de ligar: %v", err)
		p.mostrar(w, http.StatusServiceUnavailable, tela{Titulo: "Sem resposta da AWS", Texto: "Não foi possível consultar a máquina agora. Tente de novo em instantes.", Atualizar: 30})
		return
	}
	if estado != "stopped" {
		p.mostrar(w, http.StatusConflict, telaDoEstado(estado))
		return
	}

	if err := p.instancia.Ligar(r.Context()); err != nil {
		log.Printf("porteiro: ligar a máquina: %v", err)
		t := telaDoEstado("stopped")
		t.Erro = "A AWS recusou o pedido de ligar. Tente de novo em instantes."
		p.mostrar(w, http.StatusBadGateway, t)
		return
	}

	log.Println("porteiro: admin ligou a máquina do jogo")
	// Depois de um POST, manda o navegador para a página (o F5 não liga de novo).
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// servirFundo entrega uma imagem embutida. O navegador guarda por um dia (o
// CloudFront não guarda nada deste caminho).
func servirFundo(nome, tipo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dados, err := fundos.ReadFile(nome)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(dados)
	}
}

// servirFundoDaHora entrega uma das cenas do horário (hora-noite.gif...).
func servirFundoDaHora(w http.ResponseWriter, r *http.Request) {
	arquivo := r.PathValue("arquivo")
	m := arquivoDeHora.FindStringSubmatch(arquivo)
	if m == nil {
		http.NotFound(w, r)
		return
	}
	servirFundo("fundos/"+arquivo, "image/"+m[2])(w, r)
}

func (p *Porteiro) mostrar(w http.ResponseWriter, status int, t tela) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store") // o CloudFront nunca guarda esta página
	w.WriteHeader(status)
	if err := modelo.Execute(w, t); err != nil {
		log.Printf("porteiro: montar a página: %v", err)
	}
}

var modelo = template.Must(template.New("porteiro").Parse(`<!doctype html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{if .Atualizar}}<meta http-equiv="refresh" content="{{.Atualizar}}">{{end}}
<title>pz-api · {{.Titulo}}</title>
<script>
  // Cena do horário (o mesmo quadro do painel, em frontend/src/Fundo.tsx).
  // Sem JavaScript, fica a cena clássica.
  (function () {
    var h = new Date().getHours();
    var c = h < 5 ? "neve" : h < 9 ? "amanhecer" : h < 12 ? "chuva" : h < 15 ? "calor" : h < 17 ? "sol" : h < 19 ? "tempestade" : "noite";
    document.documentElement.setAttribute("data-clima", c);
  })();
</script>
<style>
  body { margin: 0; min-height: 100vh; display: flex; flex-direction: column; align-items: center; background-color: #09090b; color: #f4f4f5; font-family: system-ui, sans-serif; }
  /* A cena em pixel art no topo, desbotando para o escuro (versão parada para quem reduz animações). */
  .cena { position: fixed; inset: 0 0 auto 0; aspect-ratio: 16 / 9; min-height: 420px; max-height: 100vh; background: #09090b url(/porteiro/fundo.gif) center top / cover no-repeat; image-rendering: pixelated; z-index: -2; }
  .cena::after { content: ""; position: absolute; inset: 0; background: linear-gradient(to bottom, rgba(9,9,11,0.1), rgba(9,9,11,0.45) 60%, #09090b); }
  @media (prefers-reduced-motion: reduce) { .cena { background-image: url(/porteiro/fundo.png); } }
{{range .Climas}}  html[data-clima="{{.}}"] .cena { background-image: url(/porteiro/fundos/hora-{{.}}.gif); }
  @media (prefers-reduced-motion: reduce) { html[data-clima="{{.}}"] .cena { background-image: url(/porteiro/fundos/hora-{{.}}.png); } }
{{end}}
  main { box-sizing: border-box; width: min(360px, calc(100% - 32px)); margin: max(28vh, 160px) 0 48px; background: rgba(24,24,27,0.88); border: 1px solid #27272a; border-radius: 12px; padding: 24px; backdrop-filter: blur(4px); }
  .marca { display: flex; align-items: center; gap: 10px; font-weight: 600; margin-bottom: 20px; }
  .icone { width: 32px; height: 32px; border-radius: 8px; background: #7c3aed; }
  h1 { font-size: 18px; margin: 0 0 6px; }
  p { color: #a1a1aa; font-size: 14px; line-height: 1.5; margin: 0 0 16px; }
  label { display: block; font-size: 14px; margin-bottom: 6px; }
  input { width: 100%; box-sizing: border-box; padding: 10px 12px; border-radius: 8px; border: 1px solid #3f3f46; background: #09090b; color: #f4f4f5; font-size: 15px; }
  button { width: 100%; margin-top: 14px; padding: 10px; border: 0; border-radius: 8px; background: #7c3aed; color: white; font-size: 15px; cursor: pointer; }
  button:hover { background: #8b5cf6; }
  .erro { background: #450a0a; border: 1px solid #7f1d1d; color: #fca5a5; padding: 8px 12px; border-radius: 8px; font-size: 14px; }
</style>
</head>
<body>
<div class="cena" aria-hidden="true"></div>
<main>
  <div class="marca"><span class="icone"></span>pz-api</div>
  <h1>{{.Titulo}}</h1>
  <p>{{.Texto}}</p>
  {{if .Erro}}<p class="erro" role="alert">{{.Erro}}</p>{{end}}
  {{if .Formulario}}
  <form method="post" action="/porteiro/ligar">
    <label for="senha">Senha de admin</label>
    <input id="senha" name="senha" type="password" autocomplete="current-password" required autofocus>
    <button type="submit">Ligar o servidor</button>
  </form>
  {{end}}
</main>
</body>
</html>
`))

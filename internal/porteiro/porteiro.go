// Package porteiro é a "campainha" do servidor: uma página pequena que aparece
// quando a máquina do jogo está desligada e deixa só o admin ligá-la, com a
// senha de admin. Não guarda estado nenhum: cada pedido pergunta à AWS como a
// máquina está. Na AWS roda como função Lambda, atrás do CloudFront.
package porteiro

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// limiteCorpo: o formulário só tem a senha; mais que isso é recusado.
const limiteCorpo = 1 << 10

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
}

// New confere o hash (bcrypt) da senha de admin e cria o porteiro.
func New(i Instancia, hashSenha []byte) (*Porteiro, error) {
	if _, err := bcrypt.Cost(hashSenha); err != nil {
		return nil, fmt.Errorf("hash da senha de admin inválido (gere com: go run ./cmd/porteiro gerar-hash): %w", err)
	}
	return &Porteiro{instancia: i, hashSenha: hashSenha, esperaErro: time.Second}, nil
}

// Rotas: qualquer GET mostra a página (o CloudFront manda para cá qualquer
// endereço quando a máquina está fora do ar); o POST liga.
func (p *Porteiro) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /porteiro/ligar", p.ligar)
	mux.HandleFunc("GET /", p.pagina)
	return mux
}

// tela é o que o modelo HTML mostra.
type tela struct {
	Titulo     string
	Texto      string
	Erro       string
	Formulario bool
	Atualizar  int // segundos para recarregar sozinha; 0 = não recarrega
}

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
	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}

	err := bcrypt.CompareHashAndPassword(p.hashSenha, []byte(r.PostFormValue("senha")))
	if err != nil {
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
<style>
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #09090b; color: #f4f4f5; font-family: system-ui, sans-serif; }
  main { width: min(360px, calc(100% - 32px)); background: #18181b; border: 1px solid #27272a; border-radius: 12px; padding: 24px; }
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

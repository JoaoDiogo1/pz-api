package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/aws"
	"github.com/JoaoDiogo1/pz-api/internal/custos"
	"github.com/JoaoDiogo1/pz-api/internal/demo"
	"github.com/JoaoDiogo1/pz-api/internal/estatisticas"
	"github.com/JoaoDiogo1/pz-api/internal/eventos"
	pzhttp "github.com/JoaoDiogo1/pz-api/internal/http"
	"github.com/JoaoDiogo1/pz-api/internal/jobs"
	"github.com/JoaoDiogo1/pz-api/internal/logjogo"
	"github.com/JoaoDiogo1/pz-api/internal/maquina"
	"github.com/JoaoDiogo1/pz-api/internal/mundo"
	"github.com/JoaoDiogo1/pz-api/internal/ociosidade"
	"github.com/JoaoDiogo1/pz-api/internal/origem"
	"github.com/JoaoDiogo1/pz-api/internal/ponte"
	"github.com/JoaoDiogo1/pz-api/internal/presenca"
	"github.com/JoaoDiogo1/pz-api/internal/ranking"
	"github.com/JoaoDiogo1/pz-api/internal/rcon"
	"github.com/JoaoDiogo1/pz-api/internal/server"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

const (
	enderecoHTTP          = ":8080"
	intervaloPresenca     = 15 * time.Second
	intervaloEstatisticas = 5 * time.Minute
	prazoDesligamento     = 10 * time.Second
	intervaloPainelJogo   = 20 * time.Second
	intervaloOciosidade   = time.Minute
	ociosoPadrao          = 30 * time.Minute

	// Demoras fingidas do modo demonstração (PZ_DEMO=true).
	demoraInstanciaDemo = 10 * time.Second
	demoraJogoDemo      = 15 * time.Second
	demoraBackupDemo    = 8 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	modoDemo, err := lerModoDemo()
	if err != nil {
		return err
	}

	var instancia server.ClienteInstancia
	var remoto server.ExecutorRemoto
	var remotoDemo *demo.Remoto // só no modo demonstração; nil no modo real
	if modoDemo {
		log.Println("MODO DEMONSTRAÇÃO: instância e servidor do jogo de mentira, nada é enviado à AWS")
		instanciaDemo := demo.NewInstancia(demoraInstanciaDemo)
		remotoDemo = demo.NewRemoto(instanciaDemo, demoraJogoDemo, demoraBackupDemo)
		instancia = instanciaDemo
		remoto = remotoDemo
	} else {
		instancia, remoto, err = conectarAWS(ctx)
		if err != nil {
			return err
		}
	}
	servidor := server.NewServidor(instancia, remoto, jobs.NewRegistro())

	caminhoDB := os.Getenv("PZ_DB_PATH")
	if caminhoDB == "" {
		caminhoDB = "pz-api.db"
	}

	s, err := store.Open(caminhoDB)
	if err != nil {
		return fmt.Errorf("erro ao abrir banco: %w", err)
	}
	defer s.Close()

	if err := s.CriarTabelas(ctx); err != nil {
		return fmt.Errorf("erro ao criar tabelas: %w", err)
	}

	usuarios := auth.NewGerenciadorUsuarios(s)

	// Histórico de eventos: os jobs, o vigia e o painel anotam nele.
	registroEventos := eventos.New(s)
	servidor.AnotarEventosEm(registroEventos)
	registroEventos.Registrar("sistema", eventos.TipoAPI, "API iniciou (a máquina ligou)")

	coletor, opcoes, err := configurarPresenca(ctx, remotoDemo)
	if err != nil {
		return err
	}

	if err := configurarOciosidade(ctx, servidor, coletor, registroEventos); err != nil {
		return err
	}

	if err := ligarAoIniciar(servidor); err != nil {
		return err
	}

	cookieSeguro, err := lerCookieSeguro()
	if err != nil {
		return err
	}
	opcoes = append(opcoes, pzhttp.ComCookieSeguro(cookieSeguro))

	segredoOrigem, err := lerSegredoOrigem()
	if err != nil {
		return err
	}
	opcoes = append(opcoes, pzhttp.ComSegredoOrigem(segredoOrigem))

	opcoesEstatisticas, err := configurarEstatisticas(ctx, modoDemo)
	if err != nil {
		return err
	}
	opcoes = append(opcoes, opcoesEstatisticas...)

	opcoesAdmin, err := configurarAdmin(ctx, modoDemo, remoto, registroEventos)
	if err != nil {
		return err
	}
	opcoes = append(opcoes, opcoesAdmin...)

	opcaoRanking, err := configurarRanking(modoDemo, s)
	if err != nil {
		return err
	}
	if opcaoRanking != nil {
		opcoes = append(opcoes, opcaoRanking)
	}

	opcaoMundo, err := configurarMundo(modoDemo)
	if err != nil {
		return err
	}
	if opcaoMundo != nil {
		opcoes = append(opcoes, opcaoMundo)
	}

	if pasta := os.Getenv("PZ_PONTE_DIR"); pasta != "" {
		log.Printf("mod PZ API Ponte: lendo %s/%s e %s", pasta, ponte.ArquivoEventos, ponte.ArquivoFotos)
		opcoes = append(opcoes, pzhttp.ComPonte(ponte.NewLeitor(pasta)))
	} else {
		log.Println("mod PZ API Ponte desativado (PZ_PONTE_DIR vazia)")
	}

	handlers := pzhttp.NewHandlers(servidor, usuarios, opcoes...)

	// Recado para o mod: a tag de cada jogador e as medalhas novas (o jogo lê
	// e mostra em cima dos personagens). Precisa poder gravar na pasta.
	if pasta := os.Getenv("PZ_PONTE_DIR"); pasta != "" {
		log.Printf("mod PZ API Ponte: gravando %s/%s a cada %s", pasta, ponte.ArquivoPainel, intervaloPainelJogo)
		go handlers.ExportarParaOJogo(ctx, pasta, intervaloPainelJogo)
	}

	ouvinte, err := net.Listen("tcp", enderecoHTTP)
	if err != nil {
		return fmt.Errorf("erro ao abrir a porta %s: %w", enderecoHTTP, err)
	}

	srv := &http.Server{
		Handler:           handlers.Rotas(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	erroServidor := make(chan error, 1)
	go func() {
		erroServidor <- srv.Serve(ouvinte)
	}()
	log.Printf("pz-api ouvindo em %s", ouvinte.Addr())

	select {
	case err := <-erroServidor:
		return fmt.Errorf("erro ao subir servidor HTTP: %w", err)
	case <-ctx.Done():
	}

	parar()
	log.Println("sinal recebido, desligando a pz-api...")

	ctxDesligar, cancelar := context.WithTimeout(context.Background(), prazoDesligamento)
	defer cancelar()

	if err := srv.Shutdown(ctxDesligar); err != nil {
		return fmt.Errorf("erro ao desligar o servidor HTTP: %w", err)
	}

	log.Println("pz-api desligada com sucesso")
	return nil
}

// lerModoDemo lê PZ_DEMO. Vazia significa desligado; true/1 liga; false/0
// desliga; qualquer outro valor é erro de configuração.
func lerModoDemo() (bool, error) {
	valor := os.Getenv("PZ_DEMO")
	if valor == "" {
		return false, nil
	}
	ligado, err := strconv.ParseBool(valor)
	if err != nil {
		return false, fmt.Errorf("PZ_DEMO inválida (%q): use true ou false", valor)
	}
	return ligado, nil
}

// conectarAWS monta os adaptadores reais de EC2 e SSM a partir das variáveis
// de ambiente. Não chama a AWS ainda: só prepara os clientes.
func conectarAWS(ctx context.Context) (server.ClienteInstancia, server.ExecutorRemoto, error) {
	instanceID := os.Getenv("PZ_INSTANCE_ID")
	if instanceID == "" {
		return nil, nil, errors.New("variável PZ_INSTANCE_ID não definida (ou use PZ_DEMO=true)")
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "sa-east-1"
	}

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if profile := os.Getenv("AWS_PROFILE"); profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("erro ao carregar configuração da AWS: %w", err)
	}

	instancia := aws.NewEC2(ec2.NewFromConfig(cfg), instanceID)
	remoto := aws.NewSSM(ssm.NewFromConfig(cfg), instanceID)
	return instancia, remoto, nil
}

// configurarPresenca liga a presença de jogadores pelo RCON. No modo
// demonstração (remotoDemo não nil) e sem RCON configurado, usa jogadores de
// mentira que aparecem online enquanto o jogo fingido estiver rodando.
// Devolve também o coletor (nil sem presença), que o vigia de ociosidade usa.
func configurarPresenca(ctx context.Context, remotoDemo *demo.Remoto) (*presenca.Coletor, []pzhttp.Opcao, error) {
	endereco := os.Getenv("PZ_RCON_ADDR")
	senha := os.Getenv("PZ_RCON_PASSWORD")

	switch {
	case endereco == "" && senha == "" && remotoDemo != nil:
		nomes := lerJogadoresDemo()
		coletor := presenca.NewColetor(demo.NewJogadores(remotoDemo, nomes...))
		go coletor.Rodar(ctx, intervaloPresenca)
		log.Printf("presença de jogadores de demonstração ativada (%d online com o jogo ligado)", len(nomes))
		return coletor, []pzhttp.Opcao{pzhttp.ComPresenca(coletor)}, nil
	case endereco == "" && senha == "":
		log.Println("presença de jogadores desativada (PZ_RCON_ADDR e PZ_RCON_PASSWORD vazias)")
		return nil, nil, nil
	case endereco == "" || senha == "":
		return nil, nil, errors.New("PZ_RCON_ADDR e PZ_RCON_PASSWORD precisam ser definidas juntas")
	}

	cliente := rcon.NewCliente(endereco, senha)
	coletor := presenca.NewColetor(cliente)
	go coletor.Rodar(ctx, intervaloPresenca)

	log.Printf("presença de jogadores ativada: RCON em %s, consulta a cada %s", endereco, intervaloPresenca)
	return coletor, []pzhttp.Opcao{pzhttp.ComPresenca(coletor)}, nil
}

// lerJogadoresDemo diz quem aparece online no modo demonstração. Sem a
// variável, os três de sempre; PZ_DEMO_JOGADORES="" simula o servidor vazio
// (serve para testar o desligamento por ociosidade).
func lerJogadoresDemo() []string {
	valor, definida := os.LookupEnv("PZ_DEMO_JOGADORES")
	if !definida {
		return []string{"Diogo", "Pedro", "Corvo Negro"}
	}
	var nomes []string
	for _, nome := range strings.Split(valor, ",") {
		if nome = strings.TrimSpace(nome); nome != "" {
			nomes = append(nomes, nome)
		}
	}
	return nomes
}

// configurarOciosidade liga o desligamento automático: com o jogo pronto e
// vazio por PZ_DESLIGAR_OCIOSO (padrão 30m; "0" desativa), o vigia dispara o
// mesmo desligar do botão, com backup. Sem presença, não liga: sem saber quem
// está online, ele não decide nada.
func configurarOciosidade(ctx context.Context, servidor *server.Servidor, coletor *presenca.Coletor, anotador *eventos.Registro) error {
	limite, err := lerLimiteOcioso()
	if err != nil {
		return err
	}

	switch {
	case limite == 0:
		log.Println("desligamento por ociosidade desativado (PZ_DESLIGAR_OCIOSO=0)")
		return nil
	case coletor == nil:
		log.Println("desligamento por ociosidade desativado: precisa da presença de jogadores")
		return nil
	}

	vigia := ociosidade.New(coletor, servidor, limite)
	vigia.AnotarEventosEm(anotador)
	go vigia.Rodar(ctx, intervaloOciosidade)
	log.Printf("desligamento por ociosidade ativado: pronto e vazio por %s, conferido a cada %s", limite, intervaloOciosidade)
	return nil
}

// ligarAoIniciar: com PZ_LIGAR_AO_INICIAR=true (API morando na máquina do
// jogo), a API liga o jogo assim que sobe, porque o porteiro só liga a
// máquina. Uma falha aqui não derruba a API: o botão Ligar do painel continua.
func ligarAoIniciar(servidor *server.Servidor) error {
	valor := os.Getenv("PZ_LIGAR_AO_INICIAR")
	if valor == "" {
		return nil
	}
	ligar, err := strconv.ParseBool(valor)
	if err != nil {
		return fmt.Errorf("PZ_LIGAR_AO_INICIAR inválida (%q): use true ou false", valor)
	}
	if !ligar {
		return nil
	}

	job, err := servidor.IniciarLigar()
	if err != nil {
		log.Printf("não deu para ligar o jogo ao iniciar: %v", err)
		return nil
	}
	log.Printf("ligando o jogo ao iniciar a API (job %s)", job.ID)
	return nil
}

// lerLimiteOcioso lê PZ_DESLIGAR_OCIOSO. Vazia = 30m; "0" = desativado; menos
// de 1 minuto é recusado (o vigia confere de minuto em minuto).
func lerLimiteOcioso() (time.Duration, error) {
	valor := os.Getenv("PZ_DESLIGAR_OCIOSO")
	if valor == "" {
		return ociosoPadrao, nil
	}
	limite, err := time.ParseDuration(valor)
	if err != nil || limite < 0 || (limite > 0 && limite < time.Minute) {
		return 0, fmt.Errorf("PZ_DESLIGAR_OCIOSO inválida (%q): use 30m, 1h... (mínimo 1m) ou 0 para desativar", valor)
	}
	return limite, nil
}

// configurarEstatisticas liga o serviço de estatísticas quando PZ_LOG_USUARIOS
// aponta para o arquivo de log de usuários do jogo. Vazia significa desligado,
// exceto no modo demonstração, que usa um log de mentira.
func configurarEstatisticas(ctx context.Context, modoDemo bool) ([]pzhttp.Opcao, error) {
	caminho := os.Getenv("PZ_LOG_USUARIOS")
	if caminho == "" && modoDemo {
		servico := estatisticas.NewServico(demo.NewFonteLog(), time.UTC)
		go servico.Rodar(ctx, intervaloEstatisticas)
		log.Println("estatísticas de demonstração ativadas")
		return []pzhttp.Opcao{pzhttp.ComEstatisticas(servico)}, nil
	}
	if caminho == "" {
		log.Println("estatísticas desativadas (PZ_LOG_USUARIOS vazia)")
		return nil, nil
	}

	nomeFuso := os.Getenv("PZ_LOG_FUSO")
	if nomeFuso == "" {
		nomeFuso = "UTC" // AJUSTAR: confirmar em que fuso o servidor escreve o log
	}
	fuso, err := time.LoadLocation(nomeFuso)
	if err != nil {
		return nil, fmt.Errorf("PZ_LOG_FUSO inválida (%q): %w", nomeFuso, err)
	}

	servico := estatisticas.NewServico(estatisticas.NewFonteArquivo(caminho), fuso)
	go servico.Rodar(ctx, intervaloEstatisticas)

	log.Printf("estatísticas ativadas: lendo %s (fuso %s) a cada %s", caminho, fuso, intervaloEstatisticas)
	return []pzhttp.Opcao{pzhttp.ComEstatisticas(servico)}, nil
}

// configurarAdmin liga as peças do painel de admin: saúde da máquina (do
// /proc), diagnóstico (comandos fixos pelo SSM), log do jogo ao vivo
// (PZ_LOG_CONSOLE), histórico de eventos e gasto do mês (Cost Explorer, com
// PZ_LIMITE_MENSAL_USD só para exibir; PZ_GASTO=false desliga).
func configurarAdmin(ctx context.Context, modoDemo bool, remoto server.ExecutorRemoto, registro *eventos.Registro) ([]pzhttp.Opcao, error) {
	opcoes := []pzhttp.Opcao{pzhttp.ComSaude(maquina.New()), pzhttp.ComEventos(registro)}

	if modoDemo {
		opcoes = append(opcoes, pzhttp.ComDiagnostico(demo.Diagnostico{}))
	} else {
		opcoes = append(opcoes, pzhttp.ComDiagnostico(remoto))
	}

	caminhoLog := os.Getenv("PZ_LOG_CONSOLE")
	if caminhoLog == "" && modoDemo {
		var err error
		if caminhoLog, err = demo.NewLogConsole(ctx, 3*time.Second); err != nil {
			return nil, fmt.Errorf("criar o log de demonstração: %w", err)
		}
	}
	if caminhoLog != "" {
		opcoes = append(opcoes, pzhttp.ComLogJogo(logjogo.New(caminhoLog)))
		log.Printf("log do jogo ao vivo: lendo %s", caminhoLog)
	} else {
		log.Println("log do jogo ao vivo desativado (PZ_LOG_CONSOLE vazia)")
	}

	limite := 10.0
	if v := os.Getenv("PZ_LIMITE_MENSAL_USD"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("PZ_LIMITE_MENSAL_USD inválida (%q): use um número maior que zero", v)
		}
		limite = n
	}
	cache := os.Getenv("PZ_GASTO_CACHE")
	if cache == "" {
		cache = "gasto.json"
	}
	switch {
	case os.Getenv("PZ_GASTO") == "false":
		log.Println("gasto do mês desativado (PZ_GASTO=false)")
	case modoDemo:
		opcoes = append(opcoes, pzhttp.ComGasto(custos.New(custos.Demonstracao{}, "", limite)))
	default:
		// A API do Cost Explorer só existe em us-east-1.
		opcoesCfg := []func(*config.LoadOptions) error{config.WithRegion("us-east-1")}
		if perfil := os.Getenv("AWS_PROFILE"); perfil != "" {
			opcoesCfg = append(opcoesCfg, config.WithSharedConfigProfile(perfil))
		}
		cfg, err := config.LoadDefaultConfig(ctx, opcoesCfg...)
		if err != nil {
			return nil, fmt.Errorf("erro ao carregar configuração da AWS para o Cost Explorer: %w", err)
		}
		cliente := custos.NewCostExplorer(costexplorer.NewFromConfig(cfg))
		opcoes = append(opcoes, pzhttp.ComGasto(custos.New(cliente, cache, limite)))
		log.Printf("gasto do mês ativado: Cost Explorer no máximo 1x por dia (guardado em %s)", cache)
	}
	return opcoes, nil
}

// configurarRanking liga o ranking e as temporadas. Lê os *PerkLog.txt da
// mesma pasta de logs das estatísticas (PZ_LOG_USUARIOS, no fuso PZ_LOG_FUSO);
// se PZ_LOG_USUARIOS for um arquivo, usa a pasta dele.
func configurarRanking(modoDemo bool, s *store.Store) (pzhttp.Opcao, error) {
	pasta := os.Getenv("PZ_LOG_USUARIOS")
	if pasta == "" && modoDemo {
		var err error
		if pasta, err = demo.NewPastaPerkLog(time.Now()); err != nil {
			return nil, fmt.Errorf("criar o PerkLog de demonstração: %w", err)
		}
	}
	if pasta == "" {
		log.Println("ranking desativado (PZ_LOG_USUARIOS vazia)")
		return nil, nil
	}
	if info, err := os.Stat(pasta); err == nil && !info.IsDir() {
		pasta = filepath.Dir(pasta)
	}
	nomeFuso := os.Getenv("PZ_LOG_FUSO")
	if nomeFuso == "" {
		nomeFuso = "UTC"
	}
	fuso, err := time.LoadLocation(nomeFuso)
	if err != nil {
		return nil, fmt.Errorf("PZ_LOG_FUSO inválida (%q): %w", nomeFuso, err)
	}
	log.Printf("ranking ativado: PerkLog em %s (fuso %s)", pasta, fuso)
	return pzhttp.ComRanking(ranking.NewLeitor(pasta, fuso), s), nil
}

// configurarMundo liga GET /mundo (versão, mapa, mods e regras do mundo) a
// partir de PZ_MUNDO_INI (o servertest.ini). PZ_WORKSHOP_DIR dá o nome dos
// mods e PZ_LOG_CONSOLE, a versão do jogo; as duas são opcionais.
func configurarMundo(modoDemo bool) (pzhttp.Opcao, error) {
	cfg := mundo.Config{
		Ini:      os.Getenv("PZ_MUNDO_INI"),
		Workshop: os.Getenv("PZ_WORKSHOP_DIR"),
		Console:  os.Getenv("PZ_LOG_CONSOLE"),
	}
	if cfg.Ini == "" && modoDemo {
		var err error
		if cfg.Ini, cfg.Workshop, cfg.Console, err = demo.NewMundo(); err != nil {
			return nil, fmt.Errorf("criar o mundo de demonstração: %w", err)
		}
	}
	if cfg.Ini == "" {
		log.Println("informações do mundo desativadas (PZ_MUNDO_INI vazia)")
		return nil, nil
	}
	log.Printf("informações do mundo: lendo %s", cfg.Ini)
	return pzhttp.ComMundo(mundo.New(cfg)), nil
}

// lerSegredoOrigem lê PZ_SEGREDO_ORIGEM: o valor do cabeçalho secreto que o
// CloudFront acrescenta (terraform output -raw segredo_origem). Vazia = não
// confere (desenvolvimento local); curta demais é erro de configuração.
func lerSegredoOrigem() (string, error) {
	segredo := os.Getenv("PZ_SEGREDO_ORIGEM")
	if segredo == "" {
		log.Println("sem cabeçalho secreto (PZ_SEGREDO_ORIGEM vazia): aceita pedidos de qualquer origem")
		return "", nil
	}
	if len(segredo) < origem.TamanhoMinimo {
		return "", fmt.Errorf("PZ_SEGREDO_ORIGEM curta demais: use pelo menos %d caracteres", origem.TamanhoMinimo)
	}
	log.Println("cabeçalho secreto do CloudFront ligado: pedidos sem ele recebem 403")
	return segredo, nil
}

// lerCookieSeguro lê PZ_COOKIE_SECURE. Vazia significa desligado; qualquer
// valor diferente de true/false (1/0) é erro de configuração.
func lerCookieSeguro() (bool, error) {
	valor := os.Getenv("PZ_COOKIE_SECURE")
	if valor == "" {
		log.Println("cookie de sessão sem Secure (PZ_COOKIE_SECURE vazia): ligue quando houver HTTPS")
		return false, nil
	}

	seguro, err := strconv.ParseBool(valor)
	if err != nil {
		return false, fmt.Errorf("PZ_COOKIE_SECURE inválida (%q): use true ou false", valor)
	}

	log.Printf("cookie de sessão com Secure = %v", seguro)
	return seguro, nil
}

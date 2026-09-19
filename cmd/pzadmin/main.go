package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/JoaoDiogo1/pz-api/internal/auth"
	"github.com/JoaoDiogo1/pz-api/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("uso: pzadmin <comando> [flags]\ncomandos disponíveis: criar-usuario")
	}

	comando := os.Args[1]

	switch comando {
	case "criar-usuario":
		criarUsuario(os.Args[2:])
	default:
		log.Fatalf("comando desconhecido: %s", comando)
	}
}

func criarUsuario(args []string) {
	fs := flag.NewFlagSet("criar-usuario", flag.ExitOnError)
	username := fs.String("username", "", "nome de usuário (obrigatório)")
	senha := fs.String("senha", "", "senha em texto puro (obrigatório)")
	admin := fs.Bool("admin", false, "se true, cria como administrador")
	fs.Parse(args)

	if *username == "" || *senha == "" {
		log.Fatal("--username e --senha são obrigatórios")
	}

	caminhoDB := os.Getenv("PZ_DB_PATH")
	if caminhoDB == "" {
		caminhoDB = "pz-api.db"
	}

	s, err := store.Open(caminhoDB)
	if err != nil {
		log.Fatalf("abrir banco: %v", err)
	}
	defer s.Close()

	ctx := context.Background()
	if err := s.CriarTabelas(ctx); err != nil {
		log.Fatalf("criar tabelas: %v", err)
	}

	g := auth.NewGerenciadorUsuarios(s)
	if err := g.CriarUsuario(ctx, *username, *senha, *admin); err != nil {
		log.Fatalf("criar usuário: %v", err)
	}

	fmt.Printf("usuário %q criado com sucesso (admin=%v)\n", *username, *admin)
}

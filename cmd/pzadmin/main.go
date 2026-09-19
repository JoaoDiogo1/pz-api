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
		log.Fatal("uso: pzadmin <comando> [flags]\ncomandos disponíveis: criar-usuario, remover-usuario")
	}

	comando := os.Args[1]

	switch comando {
	case "criar-usuario":
		criarUsuario(os.Args[2:])
	case "remover-usuario":
		removerUsuario(os.Args[2:])
	default:
		log.Fatalf("comando desconhecido: %s", comando)
	}
}

func abrirStore() *store.Store {
	caminhoDB := os.Getenv("PZ_DB_PATH")
	if caminhoDB == "" {
		caminhoDB = "pz-api.db"
	}

	s, err := store.Open(caminhoDB)
	if err != nil {
		log.Fatalf("abrir banco: %v", err)
	}

	if err := s.CriarTabelas(context.Background()); err != nil {
		log.Fatalf("criar tabelas: %v", err)
	}

	return s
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

	s := abrirStore()
	defer s.Close()

	g := auth.NewGerenciadorUsuarios(s)
	if err := g.CriarUsuario(context.Background(), *username, *senha, *admin); err != nil {
		log.Fatalf("criar usuário: %v", err)
	}

	fmt.Printf("usuário %q criado com sucesso (admin=%v)\n", *username, *admin)
}

func removerUsuario(args []string) {
	fs := flag.NewFlagSet("remover-usuario", flag.ExitOnError)
	username := fs.String("username", "", "nome de usuário a remover (obrigatório)")
	fs.Parse(args)

	if *username == "" {
		log.Fatal("--username é obrigatório")
	}

	s := abrirStore()
	defer s.Close()

	g := auth.NewGerenciadorUsuarios(s)
	if err := g.RemoverUsuario(context.Background(), *username); err != nil {
		log.Fatalf("remover usuário: %v", err)
	}

	fmt.Printf("usuário %q removido com sucesso\n", *username)
}

// Comando gerar-apikey cria uma API key, grava somente o hash no banco e
// mostra a chave uma única vez.
//
//	go run ./cmd/gerar-apikey -nome "meu-cliente"
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode/utf8"

	"api-receitas/config"
	"api-receitas/dao"
	"api-receitas/middleware"
)

func main() {
	log.SetFlags(0)
	nome := flag.String("nome", "", "nome que identifica quem usará a chave (obrigatório)")
	flag.Parse()

	if err := executar(strings.TrimSpace(*nome)); err != nil {
		log.Fatal(err)
	}
}

func executar(nome string) error {
	if nome == "" || utf8.RuneCountInString(nome) > 100 {
		return errors.New(`informe um nome com até 100 caracteres: go run ./cmd/gerar-apikey -nome "meu-cliente"`)
	}

	cfg, err := config.Carregar()
	if err != nil {
		return err
	}
	ctx := context.Background()
	db, err := config.ConectarBanco(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	chave, err := middleware.GerarAPIKey()
	if err != nil {
		return err
	}
	id, err := dao.NovoPostgresAPIKeyDAO(db).Criar(ctx, nome, middleware.HashAPIKey(chave))
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Chave %d (%s) criada. Copie agora: ela não será exibida novamente.\n", id, nome)
	fmt.Println(chave)
	return nil
}

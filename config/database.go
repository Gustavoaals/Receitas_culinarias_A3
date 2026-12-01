// Package config lê as variáveis de ambiente e abre a conexão com o banco.
package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq" // registra o driver "postgres" no database/sql
)

// Config contém as configurações do servidor.
type Config struct {
	DatabaseURL string
	Host        string
	Porta       string
}

// Carregar lê DATABASE_URL (obrigatória), HOST e PORT.
func Carregar() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Host:        valorOuPadrao("HOST", "127.0.0.1"),
		Porta:       valorOuPadrao("PORT", "8080"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("a variável de ambiente DATABASE_URL não está definida (consulte o README)")
	}
	if porta, err := strconv.Atoi(cfg.Porta); err != nil || porta < 1 || porta > 65535 {
		return Config{}, errors.New("a variável de ambiente PORT deve ser um número entre 1 e 65535")
	}
	return cfg, nil
}

func valorOuPadrao(nome, padrao string) string {
	if valor := os.Getenv(nome); valor != "" {
		return valor
	}
	return padrao
}

// senhaMalCodificada detecta caracteres como "#", "/" ou "?" sem codificação na
// senha. Eles deslocam o restante da URL, e um pedaço da senha poderia ser
// tratado como host ou porta e aparecer em uma mensagem de erro.
func senhaMalCodificada(original string, endereco *url.URL) bool {
	return endereco.Fragment != "" || (endereco.User == nil && strings.Contains(original, "@"))
}

// ConectarBanco abre o pool de conexões e confirma que o banco responde.
// As mensagens de erro nunca incluem a URL, que contém a senha.
func ConectarBanco(ctx context.Context, databaseURL string) (*sql.DB, error) {
	// O erro de url.Parse reproduz a URL inteira; por isso ele é descartado.
	endereco, err := url.Parse(databaseURL)
	if err != nil || (endereco.Scheme != "postgres" && endereco.Scheme != "postgresql") || senhaMalCodificada(databaseURL, endereco) {
		return nil, errors.New("DATABASE_URL inválida: use postgres://usuario:senha@host:porta/banco " +
			"e codifique caracteres especiais da senha")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, errors.New("não foi possível configurar a conexão com o banco")
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancelar := context.WithTimeout(ctx, 5*time.Second)
	defer cancelar()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("não foi possível conectar ao PostgreSQL: %w", err)
	}
	return db, nil
}

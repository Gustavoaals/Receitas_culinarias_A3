package config

import (
	"context"
	"strings"
	"testing"
)

func TestCarregar(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	if _, err := Carregar(); err == nil {
		t.Fatal("deveria exigir DATABASE_URL")
	}

	t.Setenv("DATABASE_URL", "postgres://exemplo@localhost/banco")
	cfg, err := Carregar()
	if err != nil || cfg.Host != "127.0.0.1" || cfg.Porta != "8080" {
		t.Fatalf("host %q, porta %q, erro %v", cfg.Host, cfg.Porta, err)
	}

	t.Setenv("PORT", "abc")
	if _, err := Carregar(); err == nil {
		t.Fatal("deveria recusar PORT inválida")
	}
}

func TestErroDeURLNaoExpoeSenha(t *testing.T) {
	for indice, endereco := range []string{
		"postgres://usuario:SegredoFicticio@localhost:porta/banco",
		"postgres://usuario:SegredoFicticio%zz@localhost/banco",
		"password=SegredoFicticio host=localhost",
		"postgres://usuario:123#SegredoFicticio@localhost/banco",
		"postgres://usuario:123/SegredoFicticio@localhost/banco",
		"postgres://usuario:123?SegredoFicticio@localhost/banco",
	} {
		_, err := ConectarBanco(context.Background(), endereco)
		if err == nil || !strings.HasPrefix(err.Error(), "DATABASE_URL inválida") {
			t.Fatalf("a URL deveria ser recusada antes da conexão (caso %d)", indice)
		}
		if strings.Contains(err.Error(), "SegredoFicticio") || strings.Contains(err.Error(), "123") {
			t.Fatal("a mensagem de erro expõe a senha")
		}
	}
}

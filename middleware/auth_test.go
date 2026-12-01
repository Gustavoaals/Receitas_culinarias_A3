package middleware

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestGerarAPIKey(t *testing.T) {
	primeira, err := GerarAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := GerarAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if primeira == segunda {
		t.Fatal("as chaves geradas são iguais")
	}
	if !strings.HasPrefix(primeira, "rc_") || len(primeira) != 46 {
		t.Fatalf("formato inesperado (tamanho %d)", len(primeira))
	}
}

func TestHashAPIKey(t *testing.T) {
	// Vetor conhecido: SHA-256 de "abc".
	const esperado = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if obtido := HashAPIKey("abc"); obtido != esperado {
		t.Fatalf("hash %s", obtido)
	}
}

func TestBasicoRecuperaPanic(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	handler := Basico(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("falha") }))
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, httptest.NewRequest("GET", "/", nil))

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", resp.Code)
	}
	if resp.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("cabeçalho de segurança ausente")
	}
}

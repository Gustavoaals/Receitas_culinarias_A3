// Package middleware contém funções que envolvem os handlers HTTP.
package middleware

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
)

// CabecalhoAPIKey é o cabeçalho HTTP que transporta a chave.
const CabecalhoAPIKey = "X-API-Key"

const (
	prefixoAPIKey       = "rc_"
	tamanhoMaximoAPIKey = 128
)

// ValidadorAPIKey consulta se um hash pertence a uma chave ativa.
type ValidadorAPIKey interface {
	ExisteAtiva(ctx context.Context, hash string) (bool, error)
}

// GerarAPIKey cria uma chave com 256 bits aleatórios.
func GerarAPIKey() (string, error) {
	aleatorio := make([]byte, 32)
	if _, err := rand.Read(aleatorio); err != nil {
		return "", fmt.Errorf("gerar chave: %w", err)
	}
	return prefixoAPIKey + base64.RawURLEncoding.EncodeToString(aleatorio), nil
}

// HashAPIKey retorna o SHA-256 da chave em hexadecimal. Um hash rápido é
// adequado aqui porque a chave é longa e aleatória; senhas escolhidas por
// pessoas exigiriam um algoritmo lento, como bcrypt ou Argon2.
func HashAPIKey(chave string) string {
	soma := sha256.Sum256([]byte(chave))
	return hex.EncodeToString(soma[:])
}

// APIKey só repassa a requisição se o cabeçalho X-API-Key for válido.
func APIKey(validador ValidadorAPIKey) func(http.Handler) http.Handler {
	return func(proximo http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			chave := r.Header.Get(CabecalhoAPIKey)
			if chave == "" || len(chave) > tamanhoMaximoAPIKey {
				responderErro(w, http.StatusUnauthorized, "API key ausente ou inválida")
				return
			}

			valida, err := validador.ExisteAtiva(r.Context(), HashAPIKey(chave))
			if err != nil {
				log.Printf("erro ao validar API key: %v", err)
				responderErro(w, http.StatusInternalServerError, "erro interno do servidor")
				return
			}
			if !valida {
				responderErro(w, http.StatusUnauthorized, "API key ausente ou inválida")
				return
			}

			proximo.ServeHTTP(w, r)
		})
	}
}

// responderErro envia um erro no mesmo formato JSON usado pelos handlers.
// A mensagem deve ser um texto fixo, sem aspas nem barras invertidas.
func responderErro(w http.ResponseWriter, status int, mensagem string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, `{"erro":"`+mensagem+`"}`+"\n"); err != nil {
		log.Printf("erro ao escrever a resposta: %v", err)
	}
}

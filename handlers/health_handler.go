package handlers

import (
	"context"
	"log"
	"net/http"
	"time"
)

// VerificadorBanco é satisfeita por *sql.DB.
type VerificadorBanco interface {
	PingContext(ctx context.Context) error
}

// Health atende GET /health e informa se a API alcança o banco de dados.
func Health(banco VerificadorBanco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancelar()

		if err := banco.PingContext(ctx); err != nil {
			log.Printf("banco de dados indisponível: %v", err)
			responderErro(w, http.StatusServiceUnavailable, "banco de dados indisponível")
			return
		}
		responderJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

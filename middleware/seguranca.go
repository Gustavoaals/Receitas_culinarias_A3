package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

// registradorStatus guarda o status enviado, para uso no log.
type registradorStatus struct {
	http.ResponseWriter
	status int
}

func (r *registradorStatus) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *registradorStatus) Write(dados []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(dados)
}

// Unwrap permite que a biblioteca padrão acesse o ResponseWriter original.
func (r *registradorStatus) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// Basico adiciona cabeçalhos de segurança, recupera panics e registra cada
// requisição. Cabeçalhos e corpos nunca são gravados no log, para não expor
// a API key.
func Basico(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		registrador := &registradorStatus{ResponseWriter: w}
		registrador.Header().Set("X-Content-Type-Options", "nosniff")
		registrador.Header().Set("Cache-Control", "no-store")

		defer func() {
			if falha := recover(); falha != nil {
				if falha == http.ErrAbortHandler {
					panic(falha)
				}
				log.Printf("panic: %v\n%s", falha, debug.Stack())
				if registrador.status == 0 {
					responderErro(registrador, http.StatusInternalServerError, "erro interno do servidor")
				}
			}
			// %q impede que quebras de linha na URL forjem entradas no log.
			log.Printf("%s %q %d %s", r.Method, r.URL.Path, registrador.status, time.Since(inicio).Round(time.Microsecond))
		}()

		proximo.ServeHTTP(registrador, r)
	})
}

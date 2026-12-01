// API REST de gerenciamento de receitas culinárias.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"api-receitas/config"
	"api-receitas/dao"
	"api-receitas/handlers"
	"api-receitas/routes"
	"api-receitas/services"
)

func main() {
	if err := executar(); err != nil {
		log.Fatal(err)
	}
}

func executar() error {
	cfg, err := config.Carregar()
	if err != nil {
		return err
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	db, err := config.ConectarBanco(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// Montagem das camadas: DAO -> Service -> Handler -> Rotas.
	receitaDAO := dao.NovoPostgresReceitaDAO(db)
	ingredienteDAO := dao.NovoPostgresIngredienteDAO(db)
	apiKeyDAO := dao.NovoPostgresAPIKeyDAO(db)

	roteador := routes.Novo(routes.Dependencias{
		Receitas:     handlers.NovoReceitaHandler(services.NovoReceitaService(receitaDAO)),
		Ingredientes: handlers.NovoIngredienteHandler(services.NovoIngredienteService(ingredienteDAO, receitaDAO)),
		Banco:        db,
		APIKeys:      apiKeyDAO,
	})

	servidor := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Porta),
		Handler:           roteador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	falha := make(chan error, 1)
	go func() {
		log.Printf("API disponível em http://%s", servidor.Addr)
		falha <- servidor.ListenAndServe()
	}()

	select {
	case err := <-falha:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Print("encerrando o servidor...")
		ctxEncerramento, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		return servidor.Shutdown(ctxEncerramento)
	}
}

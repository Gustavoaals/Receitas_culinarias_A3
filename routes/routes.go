// Package routes associa cada método e caminho ao seu handler.
package routes

import (
	"net/http"

	"api-receitas/handlers"
	"api-receitas/middleware"
)

// Dependencias reúne o que é necessário para montar as rotas.
type Dependencias struct {
	Receitas     *handlers.ReceitaHandler
	Ingredientes *handlers.IngredienteHandler
	Banco        handlers.VerificadorBanco
	APIKeys      middleware.ValidadorAPIKey
}

// Novo monta o roteador. Somente GET /health é público; todas as outras
// requisições passam pelo middleware de API key.
func Novo(d Dependencias) http.Handler {
	api := http.NewServeMux()

	api.HandleFunc("GET /receitas", d.Receitas.Listar)
	api.HandleFunc("POST /receitas", d.Receitas.Criar)
	api.HandleFunc("GET /receitas/{id}", d.Receitas.BuscarPorID)
	api.HandleFunc("PUT /receitas/{id}", d.Receitas.Atualizar)
	api.HandleFunc("DELETE /receitas/{id}", d.Receitas.Excluir)

	api.HandleFunc("GET /receitas/{id}/ingredientes", d.Ingredientes.ListarPorReceita)
	api.HandleFunc("POST /receitas/{id}/ingredientes", d.Ingredientes.Criar)
	api.HandleFunc("GET /ingredientes/{id}", d.Ingredientes.BuscarPorID)
	api.HandleFunc("PUT /ingredientes/{id}", d.Ingredientes.Atualizar)
	api.HandleFunc("DELETE /ingredientes/{id}", d.Ingredientes.Excluir)

	// Os padrões sem método só são usados quando nenhum dos anteriores
	// corresponde. Eles permitem responder 405 e 404 em JSON.
	api.Handle("/receitas", handlers.MetodoNaoPermitido("GET, HEAD, POST"))
	api.Handle("/receitas/{id}", handlers.MetodoNaoPermitido("GET, HEAD, PUT, DELETE"))
	api.Handle("/receitas/{id}/ingredientes", handlers.MetodoNaoPermitido("GET, HEAD, POST"))
	api.Handle("/ingredientes/{id}", handlers.MetodoNaoPermitido("GET, HEAD, PUT, DELETE"))
	api.HandleFunc("/", handlers.NaoEncontrado)

	raiz := http.NewServeMux()
	raiz.HandleFunc("GET /health", handlers.Health(d.Banco))
	raiz.Handle("/health", handlers.MetodoNaoPermitido("GET, HEAD"))
	raiz.Handle("/", middleware.APIKey(d.APIKeys)(api))

	return middleware.Basico(raiz)
}

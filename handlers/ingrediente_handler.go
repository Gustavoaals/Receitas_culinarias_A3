package handlers

import (
	"fmt"
	"net/http"

	"api-receitas/models"
	"api-receitas/services"
)

const ingredienteNaoEncontrado = "ingrediente não encontrado"

// IngredienteHandler atende as rotas de ingredientes.
type IngredienteHandler struct {
	service *services.IngredienteService
}

// NovoIngredienteHandler cria o handler de ingredientes.
func NovoIngredienteHandler(service *services.IngredienteService) *IngredienteHandler {
	return &IngredienteHandler{service: service}
}

// Criar atende POST /receitas/{id}/ingredientes.
func (h *IngredienteHandler) Criar(w http.ResponseWriter, r *http.Request) {
	receitaID, ok := lerID(w, r)
	if !ok {
		return
	}
	var entrada models.IngredienteInput
	if !lerJSON(w, r, &entrada) {
		return
	}
	ingrediente, err := h.service.Criar(r.Context(), receitaID, entrada)
	if err != nil {
		// Na criação, "não encontrado" se refere à receita da URL.
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/ingredientes/%d", ingrediente.ID))
	responderJSON(w, http.StatusCreated, ingrediente)
}

// ListarPorReceita atende GET /receitas/{id}/ingredientes.
func (h *IngredienteHandler) ListarPorReceita(w http.ResponseWriter, r *http.Request) {
	receitaID, ok := lerID(w, r)
	if !ok {
		return
	}
	ingredientes, err := h.service.ListarPorReceita(r.Context(), receitaID)
	if err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	responderJSON(w, http.StatusOK, ingredientes)
}

// BuscarPorID atende GET /ingredientes/{id}.
func (h *IngredienteHandler) BuscarPorID(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	ingrediente, err := h.service.BuscarPorID(r.Context(), id)
	if err != nil {
		tratarErro(w, err, ingredienteNaoEncontrado)
		return
	}
	responderJSON(w, http.StatusOK, ingrediente)
}

// Atualizar atende PUT /ingredientes/{id}.
func (h *IngredienteHandler) Atualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	var entrada models.IngredienteInput
	if !lerJSON(w, r, &entrada) {
		return
	}
	ingrediente, err := h.service.Atualizar(r.Context(), id, entrada)
	if err != nil {
		tratarErro(w, err, ingredienteNaoEncontrado)
		return
	}
	responderJSON(w, http.StatusOK, ingrediente)
}

// Excluir atende DELETE /ingredientes/{id}.
func (h *IngredienteHandler) Excluir(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	if err := h.service.Excluir(r.Context(), id); err != nil {
		tratarErro(w, err, ingredienteNaoEncontrado)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package handlers

import (
	"fmt"
	"net/http"

	"api-receitas/models"
	"api-receitas/services"
)

const receitaNaoEncontrada = "receita não encontrada"

// ReceitaHandler atende as rotas de receitas.
type ReceitaHandler struct {
	service *services.ReceitaService
}

// NovoReceitaHandler cria o handler de receitas.
func NovoReceitaHandler(service *services.ReceitaService) *ReceitaHandler {
	return &ReceitaHandler{service: service}
}

// Criar atende POST /receitas.
func (h *ReceitaHandler) Criar(w http.ResponseWriter, r *http.Request) {
	var entrada models.ReceitaInput
	if !lerJSON(w, r, &entrada) {
		return
	}
	receita, err := h.service.Criar(r.Context(), entrada)
	if err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/receitas/%d", receita.ID))
	responderJSON(w, http.StatusCreated, receita)
}

// Listar atende GET /receitas.
func (h *ReceitaHandler) Listar(w http.ResponseWriter, r *http.Request) {
	receitas, err := h.service.Listar(r.Context())
	if err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	responderJSON(w, http.StatusOK, receitas)
}

// BuscarPorID atende GET /receitas/{id}.
func (h *ReceitaHandler) BuscarPorID(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	receita, err := h.service.BuscarPorID(r.Context(), id)
	if err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	responderJSON(w, http.StatusOK, receita)
}

// Atualizar atende PUT /receitas/{id}.
func (h *ReceitaHandler) Atualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	var entrada models.ReceitaInput
	if !lerJSON(w, r, &entrada) {
		return
	}
	receita, err := h.service.Atualizar(r.Context(), id, entrada)
	if err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	responderJSON(w, http.StatusOK, receita)
}

// Excluir atende DELETE /receitas/{id}.
func (h *ReceitaHandler) Excluir(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	if err := h.service.Excluir(r.Context(), id); err != nil {
		tratarErro(w, err, receitaNaoEncontrada)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Package handlers traduz requisições HTTP em chamadas aos services.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"api-receitas/dao"
	"api-receitas/services"
)

// tamanhoMaximoCorpo limita o corpo das requisições a 1 MiB.
const tamanhoMaximoCorpo = 1 << 20

type respostaErro struct {
	Erro   string            `json:"erro"`
	Campos map[string]string `json:"campos,omitempty"`
}

func responderJSON(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Printf("erro ao escrever a resposta: %v", err)
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, respostaErro{Erro: mensagem})
}

// tratarErro converte erros das camadas internas em respostas HTTP. Detalhes
// de erros inesperados vão para o log e não são enviados ao cliente.
func tratarErro(w http.ResponseWriter, err error, naoEncontrado string) {
	var erroValidacao *services.ErroValidacao
	switch {
	case errors.As(err, &erroValidacao):
		responderJSON(w, http.StatusBadRequest, respostaErro{Erro: erroValidacao.Error(), Campos: erroValidacao.Campos})
	case errors.Is(err, dao.ErrNaoEncontrado):
		responderErro(w, http.StatusNotFound, naoEncontrado)
	default:
		log.Printf("erro interno: %v", err)
		responderErro(w, http.StatusInternalServerError, "erro interno do servidor")
	}
}

// lerID lê o parâmetro {id} da rota. O limite de 32 bits é o da coluna SERIAL.
func lerID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		responderErro(w, http.StatusBadRequest, "o id deve ser um número inteiro positivo")
		return 0, false
	}
	return id, true
}

// lerJSON decodifica o corpo da requisição de forma estrita. Em caso de
// problema, envia a resposta de erro e retorna false.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	tipo, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || tipo != "application/json" {
		responderErro(w, http.StatusUnsupportedMediaType, "o Content-Type deve ser application/json")
		return false
	}

	decodificador := json.NewDecoder(http.MaxBytesReader(w, r.Body, tamanhoMaximoCorpo))
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(destino); err != nil {
		responderErroJSON(w, err)
		return false
	}

	// Depois do objeto não pode haver mais nada.
	if err := decodificador.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var muitoGrande *http.MaxBytesError
		if errors.As(err, &muitoGrande) {
			responderErroJSON(w, err)
		} else {
			responderErro(w, http.StatusBadRequest, "o corpo deve conter um único objeto JSON")
		}
		return false
	}
	return true
}

func responderErroJSON(w http.ResponseWriter, err error) {
	var (
		muitoGrande *http.MaxBytesError
		tipoErrado  *json.UnmarshalTypeError
	)
	switch {
	case errors.As(err, &muitoGrande):
		responderErro(w, http.StatusRequestEntityTooLarge, "o corpo da requisição excede 1 MiB")
	case errors.Is(err, io.EOF):
		responderErro(w, http.StatusBadRequest, "o corpo da requisição está vazio")
	case errors.As(err, &tipoErrado) && tipoErrado.Field != "":
		responderErro(w, http.StatusBadRequest, "tipo inválido no campo "+strconv.Quote(tipoErrado.Field))
	case errors.As(err, &tipoErrado):
		responderErro(w, http.StatusBadRequest, "o corpo deve ser um objeto JSON")
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		responderErro(w, http.StatusBadRequest, "campo desconhecido: "+strings.TrimPrefix(err.Error(), "json: unknown field "))
	default:
		responderErro(w, http.StatusBadRequest, "JSON malformado")
	}
}

// NaoEncontrado responde às rotas inexistentes.
func NaoEncontrado(w http.ResponseWriter, _ *http.Request) {
	responderErro(w, http.StatusNotFound, "rota não encontrada")
}

// MetodoNaoPermitido responde 405 e informa os métodos aceitos pela rota.
func MetodoNaoPermitido(permitidos string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", permitidos)
		responderErro(w, http.StatusMethodNotAllowed, "método não permitido")
	}
}

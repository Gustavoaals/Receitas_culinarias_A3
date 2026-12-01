package routes_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"api-receitas/dao"
	"api-receitas/handlers"
	"api-receitas/middleware"
	"api-receitas/models"
	"api-receitas/routes"
	"api-receitas/services"
)

const chaveTeste = "rc_chave_usada_somente_nos_testes"

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// Os DAOs falsos abaixo substituem o PostgreSQL. Isso é possível porque os
// services dependem das interfaces do pacote dao.

type receitasFalsas struct {
	dados   map[int64]models.Receita
	proximo int64
	falha   error
}

func (f *receitasFalsas) Criar(_ context.Context, r *models.Receita) error {
	if f.falha != nil {
		return f.falha
	}
	f.proximo++
	r.ID = f.proximo
	f.dados[r.ID] = *r
	return nil
}

func (f *receitasFalsas) Listar(context.Context) ([]models.Receita, error) {
	lista := []models.Receita{}
	for _, r := range f.dados {
		lista = append(lista, r)
	}
	return lista, f.falha
}

func (f *receitasFalsas) BuscarPorID(_ context.Context, id int64) (models.Receita, error) {
	if f.falha != nil {
		return models.Receita{}, f.falha
	}
	r, ok := f.dados[id]
	if !ok {
		return r, dao.ErrNaoEncontrado
	}
	return r, nil
}

func (f *receitasFalsas) Atualizar(_ context.Context, r *models.Receita) error {
	if _, ok := f.dados[r.ID]; !ok {
		return dao.ErrNaoEncontrado
	}
	f.dados[r.ID] = *r
	return nil
}

func (f *receitasFalsas) Excluir(_ context.Context, id int64) error {
	if _, ok := f.dados[id]; !ok {
		return dao.ErrNaoEncontrado
	}
	delete(f.dados, id)
	return nil
}

type ingredientesFalsos struct {
	receitas *receitasFalsas
	dados    map[int64]models.Ingrediente
	proximo  int64
}

func (f *ingredientesFalsos) Criar(_ context.Context, i *models.Ingrediente) error {
	if _, ok := f.receitas.dados[i.ReceitaID]; !ok {
		return dao.ErrNaoEncontrado
	}
	f.proximo++
	i.ID = f.proximo
	f.dados[i.ID] = *i
	return nil
}

func (f *ingredientesFalsos) ListarPorReceita(_ context.Context, id int64) ([]models.Ingrediente, error) {
	lista := []models.Ingrediente{}
	for _, i := range f.dados {
		if i.ReceitaID == id {
			lista = append(lista, i)
		}
	}
	return lista, nil
}

func (f *ingredientesFalsos) BuscarPorID(_ context.Context, id int64) (models.Ingrediente, error) {
	i, ok := f.dados[id]
	if !ok {
		return i, dao.ErrNaoEncontrado
	}
	return i, nil
}

func (f *ingredientesFalsos) Atualizar(_ context.Context, i *models.Ingrediente) error {
	atual, ok := f.dados[i.ID]
	if !ok {
		return dao.ErrNaoEncontrado
	}
	i.ReceitaID = atual.ReceitaID
	f.dados[i.ID] = *i
	return nil
}

func (f *ingredientesFalsos) Excluir(_ context.Context, id int64) error {
	if _, ok := f.dados[id]; !ok {
		return dao.ErrNaoEncontrado
	}
	delete(f.dados, id)
	return nil
}

type chavesFalsas struct{ falha error }

func (f chavesFalsas) ExisteAtiva(_ context.Context, hash string) (bool, error) {
	return hash == middleware.HashAPIKey(chaveTeste), f.falha
}

type bancoFalso struct{ falha error }

func (b bancoFalso) PingContext(context.Context) error { return b.falha }

type ambiente struct {
	api      http.Handler
	receitas *receitasFalsas
}

func novoAmbiente(chaves chavesFalsas, banco bancoFalso) ambiente {
	receitas := &receitasFalsas{dados: map[int64]models.Receita{}}
	ingredientes := &ingredientesFalsos{receitas: receitas, dados: map[int64]models.Ingrediente{}}
	api := routes.Novo(routes.Dependencias{
		Receitas:     handlers.NovoReceitaHandler(services.NovoReceitaService(receitas)),
		Ingredientes: handlers.NovoIngredienteHandler(services.NovoIngredienteService(ingredientes, receitas)),
		Banco:        banco,
		APIKeys:      chaves,
	})
	return ambiente{api: api, receitas: receitas}
}

func (a ambiente) chamar(metodo, caminho, corpo, chave, tipo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if chave != "" {
		req.Header.Set(middleware.CabecalhoAPIKey, chave)
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	resp := httptest.NewRecorder()
	a.api.ServeHTTP(resp, req)
	return resp
}

const (
	receitaValida     = `{"nome":"Bolo","descricao":"Simples","tempo_preparo":40,"rendimento":8}`
	ingredienteValido = `{"nome":"Farinha","quantidade":2.5,"unidade_medida":"xícara"}`
)

// Os casos são executados em ordem e compartilham o mesmo estado.
func TestRotas(t *testing.T) {
	a := novoAmbiente(chavesFalsas{}, bancoFalso{})
	grande := `{"nome":"` + strings.Repeat("a", 1<<20) + `"}`

	casos := []struct {
		nome, metodo, caminho, corpo string
		status                       int
	}{
		{"lista vazia", "GET", "/receitas", "", 200},
		{"cria receita", "POST", "/receitas", receitaValida, 201},
		{"lista receitas", "GET", "/receitas", "", 200},
		{"busca receita", "GET", "/receitas/1", "", 200},
		{"atualiza receita", "PUT", "/receitas/1", receitaValida, 200},
		{"receita inexistente", "GET", "/receitas/999", "", 404},
		{"atualiza inexistente", "PUT", "/receitas/999", receitaValida, 404},
		{"exclui inexistente", "DELETE", "/receitas/999", "", 404},
		{"id não numérico", "GET", "/receitas/abc", "", 400},
		{"id zero", "GET", "/receitas/0", "", 400},
		{"id negativo", "DELETE", "/receitas/-1", "", 400},
		{"id acima de 32 bits", "GET", "/receitas/2147483648", "", 400},
		{"corpo vazio", "POST", "/receitas", "", 400},
		{"JSON malformado", "POST", "/receitas", `{"nome":`, 400},
		{"corpo null", "POST", "/receitas", `null`, 400},
		{"array", "POST", "/receitas", `[]`, 400},
		{"campo desconhecido", "POST", "/receitas", `{"id":99,"nome":"x","tempo_preparo":1,"rendimento":1}`, 400},
		{"tipo errado", "POST", "/receitas", `{"nome":"x","tempo_preparo":"dez","rendimento":1}`, 400},
		{"dois objetos", "POST", "/receitas", receitaValida + receitaValida, 400},
		{"campos obrigatórios", "POST", "/receitas", `{}`, 400},
		{"nome só com espaços", "PUT", "/receitas/1", `{"nome":"   ","tempo_preparo":1,"rendimento":1}`, 400},
		{"caractere nulo", "POST", "/receitas", `{"nome":"a\u0000b","tempo_preparo":1,"rendimento":1}`, 400},
		{"corpo grande", "POST", "/receitas", grande, 413},
		{"excesso após o objeto", "POST", "/receitas", receitaValida + strings.Repeat(" ", 1<<20), 413},

		{"lista sem ingredientes", "GET", "/receitas/1/ingredientes", "", 200},
		{"cria ingrediente", "POST", "/receitas/1/ingredientes", ingredienteValido, 201},
		{"lista ingredientes", "GET", "/receitas/1/ingredientes", "", 200},
		{"lista de receita inexistente", "GET", "/receitas/999/ingredientes", "", 404},
		{"cria em receita inexistente", "POST", "/receitas/999/ingredientes", ingredienteValido, 404},
		{"ingrediente inválido", "POST", "/receitas/1/ingredientes", `{"quantidade":-1}`, 400},
		{"busca ingrediente", "GET", "/ingredientes/1", "", 200},
		{"atualiza ingrediente", "PUT", "/ingredientes/1", ingredienteValido, 200},
		{"não troca de receita", "PUT", "/ingredientes/1", `{"receita_id":2,"nome":"x","quantidade":1,"unidade_medida":"g"}`, 400},
		{"busca ingrediente inexistente", "GET", "/ingredientes/999", "", 404},
		{"atualiza ingrediente inexistente", "PUT", "/ingredientes/999", ingredienteValido, 404},
		{"exclui ingrediente", "DELETE", "/ingredientes/1", "", 204},
		{"exclui ingrediente de novo", "DELETE", "/ingredientes/1", "", 404},
		{"exclui receita", "DELETE", "/receitas/1", "", 204},
		{"busca receita excluída", "GET", "/receitas/1", "", 404},

		{"método não permitido na coleção", "PATCH", "/receitas", "", 405},
		{"método não permitido no item", "POST", "/receitas/1", "", 405},
		{"método não permitido em ingredientes", "DELETE", "/receitas/1/ingredientes", "", 405},
		{"método não permitido no ingrediente", "POST", "/ingredientes/1", "", 405},
		{"método não permitido no health", "POST", "/health", "", 405},
		{"rota inexistente", "GET", "/nada", "", 404},
		{"HEAD", "HEAD", "/receitas", "", 200},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			resp := a.chamar(c.metodo, c.caminho, c.corpo, chaveTeste, "application/json")
			if resp.Code != c.status {
				t.Fatalf("%s %s: status %d, esperado %d; corpo: %s", c.metodo, c.caminho, resp.Code, c.status, resp.Body)
			}
			if c.status == 405 && resp.Header().Get("Allow") == "" {
				t.Fatal("resposta 405 sem o cabeçalho Allow")
			}
			if c.status != 204 && c.metodo != "HEAD" && !json.Valid(resp.Body.Bytes()) {
				t.Fatalf("resposta não é JSON válido: %s", resp.Body)
			}
		})
	}
}

func TestCriacaoInformaLocation(t *testing.T) {
	a := novoAmbiente(chavesFalsas{}, bancoFalso{})
	resp := a.chamar("POST", "/receitas", receitaValida, chaveTeste, "application/json; charset=utf-8")
	if resp.Code != 201 || resp.Header().Get("Location") != "/receitas/1" {
		t.Fatalf("status %d, Location %q", resp.Code, resp.Header().Get("Location"))
	}
}

func TestContentTypeInvalido(t *testing.T) {
	a := novoAmbiente(chavesFalsas{}, bancoFalso{})
	for _, tipo := range []string{"", "text/plain"} {
		if resp := a.chamar("POST", "/receitas", receitaValida, chaveTeste, tipo); resp.Code != 415 {
			t.Errorf("Content-Type %q: status %d, esperado 415", tipo, resp.Code)
		}
	}
}

func TestTodasAsRotasExigemAPIKey(t *testing.T) {
	a := novoAmbiente(chavesFalsas{}, bancoFalso{})
	rotas := [][2]string{
		{"GET", "/receitas"}, {"POST", "/receitas"},
		{"GET", "/receitas/1"}, {"PUT", "/receitas/1"}, {"DELETE", "/receitas/1"},
		{"GET", "/receitas/1/ingredientes"}, {"POST", "/receitas/1/ingredientes"},
		{"GET", "/ingredientes/1"}, {"PUT", "/ingredientes/1"}, {"DELETE", "/ingredientes/1"},
		{"GET", "/nada"}, {"PATCH", "/receitas"},
	}
	chaves := []string{"", "rc_chave_errada", strings.Repeat("a", 500), middleware.HashAPIKey(chaveTeste)}
	for _, rota := range rotas {
		for _, chave := range chaves {
			resp := a.chamar(rota[0], rota[1], receitaValida, chave, "application/json")
			if resp.Code != 401 {
				t.Errorf("%s %s com chave %.12q: status %d, esperado 401", rota[0], rota[1], chave, resp.Code)
			}
		}
	}
	if len(a.receitas.dados) != 0 {
		t.Fatal("uma requisição sem autorização alterou os dados")
	}
}

func TestHealth(t *testing.T) {
	disponivel := novoAmbiente(chavesFalsas{}, bancoFalso{})
	if resp := disponivel.chamar("GET", "/health", "", "", ""); resp.Code != 200 {
		t.Errorf("status %d, esperado 200 sem API key", resp.Code)
	}
	fora := novoAmbiente(chavesFalsas{}, bancoFalso{falha: errors.New("fora do ar")})
	if resp := fora.chamar("GET", "/health", "", "", ""); resp.Code != 503 {
		t.Errorf("status %d, esperado 503", resp.Code)
	}
}

func TestErrosInternosNaoVazamDetalhes(t *testing.T) {
	segredo := errors.New("detalhe interno do banco")

	comFalhaNaChave := novoAmbiente(chavesFalsas{falha: segredo}, bancoFalso{})
	comFalhaNoDAO := novoAmbiente(chavesFalsas{}, bancoFalso{})
	comFalhaNoDAO.receitas.falha = segredo

	for _, a := range []ambiente{comFalhaNaChave, comFalhaNoDAO} {
		resp := a.chamar("GET", "/receitas", "", chaveTeste, "")
		if resp.Code != 500 || strings.Contains(resp.Body.String(), "detalhe") {
			t.Errorf("status %d, corpo %s", resp.Code, resp.Body)
		}
	}
}

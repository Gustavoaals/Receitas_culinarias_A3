package dao_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"api-receitas/config"
	"api-receitas/dao"
	"api-receitas/middleware"
	"api-receitas/models"
)

// abrirBancoDeTeste cria um schema temporário, aplica database/schema.sql e o
// remove ao final. As tabelas já existentes no banco não são alteradas.
// O usuário precisa ter permissão para criar schemas.
func abrirBancoDeTeste(t *testing.T) *sql.DB {
	t.Helper()
	endereco := os.Getenv("TEST_DATABASE_URL")
	if endereco == "" {
		t.Skip("defina TEST_DATABASE_URL para executar os testes de integração")
	}
	ctx := context.Background()

	admin, err := config.ConectarBanco(ctx, endereco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })

	schema := fmt.Sprintf("teste_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	u, err := url.Parse(endereco)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL inválida")
	}
	parametros := u.Query()
	parametros.Set("search_path", schema)
	u.RawQuery = parametros.Encode()

	db, err := config.ConectarBanco(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	script, err := os.ReadFile("../database/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(script)); err != nil {
		t.Fatalf("schema.sql falhou: %v", err)
	}
	return db
}

func TestIntegracaoReceitasEIngredientes(t *testing.T) {
	db := abrirBancoDeTeste(t)
	ctx := context.Background()
	receitas := dao.NovoPostgresReceitaDAO(db)
	ingredientes := dao.NovoPostgresIngredienteDAO(db)

	if lista, err := receitas.Listar(ctx); err != nil || lista == nil || len(lista) != 0 {
		t.Fatalf("lista inicial: %v, %v", lista, err)
	}

	// Um texto com sintaxe SQL deve ser gravado literalmente.
	malicioso := `Bolo'); DROP TABLE receitas; --`
	receita := models.Receita{Nome: malicioso, TempoPreparo: 30, Rendimento: 8}
	if err := receitas.Criar(ctx, &receita); err != nil {
		t.Fatal(err)
	}
	salva, err := receitas.BuscarPorID(ctx, receita.ID)
	if err != nil || salva.Nome != malicioso || salva.DataCriacao.IsZero() {
		t.Fatalf("receita salva: %+v, %v", salva, err)
	}

	receita.Nome = "Bolo de cenoura"
	if err := receitas.Atualizar(ctx, &receita); err != nil {
		t.Fatal(err)
	}
	if lista, err := receitas.Listar(ctx); err != nil || len(lista) != 1 || lista[0].Nome != "Bolo de cenoura" {
		t.Fatalf("lista: %v, %v", lista, err)
	}

	ingrediente := models.Ingrediente{ReceitaID: receita.ID, Nome: "Açúcar", Quantidade: 99999999.99, UnidadeMedida: "g"}
	if err := ingredientes.Criar(ctx, &ingrediente); err != nil {
		t.Fatal(err)
	}
	lido, err := ingredientes.BuscarPorID(ctx, ingrediente.ID)
	if err != nil || lido != ingrediente {
		t.Fatalf("ingrediente: %+v, %v", lido, err)
	}

	alterado := models.Ingrediente{ID: ingrediente.ID, Nome: "Sal", Quantidade: 0.01, UnidadeMedida: "kg"}
	if err := ingredientes.Atualizar(ctx, &alterado); err != nil || alterado.ReceitaID != receita.ID {
		t.Fatalf("atualização: %+v, %v", alterado, err)
	}
	if lista, err := ingredientes.ListarPorReceita(ctx, receita.ID); err != nil || len(lista) != 1 || lista[0] != alterado {
		t.Fatalf("lista de ingredientes: %v, %v", lista, err)
	}

	segundo := models.Ingrediente{ReceitaID: receita.ID, Nome: "Ovo", Quantidade: 3, UnidadeMedida: "unidade"}
	if err := ingredientes.Criar(ctx, &segundo); err != nil {
		t.Fatal(err)
	}
	if err := ingredientes.Excluir(ctx, segundo.ID); err != nil {
		t.Fatal(err)
	}

	// Registros inexistentes.
	semReceita := models.Ingrediente{ReceitaID: 999999, Nome: "x", Quantidade: 1, UnidadeMedida: "g"}
	_, errBusca := receitas.BuscarPorID(ctx, 999999)
	_, errBuscaIngrediente := ingredientes.BuscarPorID(ctx, 999999)
	for nome, err := range map[string]error{
		"buscar receita":        errBusca,
		"atualizar receita":     receitas.Atualizar(ctx, &models.Receita{ID: 999999, Nome: "x", TempoPreparo: 1, Rendimento: 1}),
		"excluir receita":       receitas.Excluir(ctx, 999999),
		"criar sem receita":     ingredientes.Criar(ctx, &semReceita),
		"buscar ingrediente":    errBuscaIngrediente,
		"atualizar ingrediente": ingredientes.Atualizar(ctx, &models.Ingrediente{ID: 999999, Nome: "x", Quantidade: 1, UnidadeMedida: "g"}),
		"excluir ingrediente":   ingredientes.Excluir(ctx, 999999),
	} {
		if !errors.Is(err, dao.ErrNaoEncontrado) {
			t.Errorf("%s: %v", nome, err)
		}
	}

	// Excluir a receita remove os ingredientes em cascata.
	if err := receitas.Excluir(ctx, receita.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ingredientes.BuscarPorID(ctx, ingrediente.ID); !errors.Is(err, dao.ErrNaoEncontrado) {
		t.Fatalf("o ingrediente deveria ter sido removido: %v", err)
	}
}

func TestIntegracaoAPIKeys(t *testing.T) {
	db := abrirBancoDeTeste(t)
	ctx := context.Background()
	chaves := dao.NovoPostgresAPIKeyDAO(db)

	chave, err := middleware.GerarAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	// O banco recusa uma chave em texto puro.
	if _, err := chaves.Criar(ctx, "texto puro", chave); err == nil || !strings.Contains(err.Error(), "criar chave") {
		t.Fatalf("o banco aceitou uma chave sem hash: %v", err)
	}

	hash := middleware.HashAPIKey(chave)
	id, err := chaves.Criar(ctx, "teste", hash)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := chaves.ExisteAtiva(ctx, hash); err != nil || !ok {
		t.Fatalf("chave ativa: %v, %v", ok, err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE api_keys SET ativa = FALSE WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if ok, err := chaves.ExisteAtiva(ctx, hash); err != nil || ok {
		t.Fatalf("chave revogada: %v, %v", ok, err)
	}
}

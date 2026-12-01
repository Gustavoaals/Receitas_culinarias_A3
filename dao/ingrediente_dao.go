package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"api-receitas/models"

	"github.com/lib/pq"
)

// codigoViolacaoChaveEstrangeira é o SQLSTATE foreign_key_violation.
const codigoViolacaoChaveEstrangeira = "23503"

// IngredienteDAO define as operações de persistência de ingredientes.
type IngredienteDAO interface {
	Criar(ctx context.Context, ingrediente *models.Ingrediente) error
	ListarPorReceita(ctx context.Context, receitaID int64) ([]models.Ingrediente, error)
	BuscarPorID(ctx context.Context, id int64) (models.Ingrediente, error)
	Atualizar(ctx context.Context, ingrediente *models.Ingrediente) error
	Excluir(ctx context.Context, id int64) error
}

// PostgresIngredienteDAO implementa IngredienteDAO usando PostgreSQL.
type PostgresIngredienteDAO struct {
	db *sql.DB
}

var _ IngredienteDAO = (*PostgresIngredienteDAO)(nil)

// NovoPostgresIngredienteDAO cria o DAO de ingredientes.
func NovoPostgresIngredienteDAO(db *sql.DB) *PostgresIngredienteDAO {
	return &PostgresIngredienteDAO{db: db}
}

// Criar insere o ingrediente. Se a receita não existir, a chave estrangeira
// falha e o método retorna ErrNaoEncontrado.
func (d *PostgresIngredienteDAO) Criar(ctx context.Context, i *models.Ingrediente) error {
	const query = `
		INSERT INTO ingredientes (receita_id, nome, quantidade, unidade_medida)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	err := d.db.QueryRowContext(ctx, query, i.ReceitaID, i.Nome, i.Quantidade, i.UnidadeMedida).Scan(&i.ID)
	if err != nil {
		var erroPG *pq.Error
		if errors.As(err, &erroPG) && erroPG.Code == codigoViolacaoChaveEstrangeira {
			return ErrNaoEncontrado
		}
		return fmt.Errorf("criar ingrediente: %w", err)
	}
	return nil
}

// ListarPorReceita retorna os ingredientes de uma receita.
func (d *PostgresIngredienteDAO) ListarPorReceita(ctx context.Context, receitaID int64) ([]models.Ingrediente, error) {
	const query = `
		SELECT id, receita_id, nome, quantidade, unidade_medida
		FROM ingredientes
		WHERE receita_id = $1
		ORDER BY id`

	linhas, err := d.db.QueryContext(ctx, query, receitaID)
	if err != nil {
		return nil, fmt.Errorf("listar ingredientes: %w", err)
	}
	defer linhas.Close()

	ingredientes := []models.Ingrediente{}
	for linhas.Next() {
		var i models.Ingrediente
		if err := linhas.Scan(&i.ID, &i.ReceitaID, &i.Nome, &i.Quantidade, &i.UnidadeMedida); err != nil {
			return nil, fmt.Errorf("ler ingrediente: %w", err)
		}
		ingredientes = append(ingredientes, i)
	}
	if err := linhas.Err(); err != nil {
		return nil, fmt.Errorf("listar ingredientes: %w", err)
	}
	return ingredientes, nil
}

// BuscarPorID retorna um ingrediente ou ErrNaoEncontrado.
func (d *PostgresIngredienteDAO) BuscarPorID(ctx context.Context, id int64) (models.Ingrediente, error) {
	const query = `
		SELECT id, receita_id, nome, quantidade, unidade_medida
		FROM ingredientes
		WHERE id = $1`

	var i models.Ingrediente
	err := d.db.QueryRowContext(ctx, query, id).
		Scan(&i.ID, &i.ReceitaID, &i.Nome, &i.Quantidade, &i.UnidadeMedida)
	if err != nil {
		return models.Ingrediente{}, fmt.Errorf("buscar ingrediente: %w", traduzirErro(err))
	}
	return i, nil
}

// Atualizar substitui os dados editáveis e preenche o ReceitaID.
func (d *PostgresIngredienteDAO) Atualizar(ctx context.Context, i *models.Ingrediente) error {
	const query = `
		UPDATE ingredientes
		SET nome = $1, quantidade = $2, unidade_medida = $3
		WHERE id = $4
		RETURNING receita_id`

	err := d.db.QueryRowContext(ctx, query, i.Nome, i.Quantidade, i.UnidadeMedida, i.ID).Scan(&i.ReceitaID)
	if err != nil {
		return fmt.Errorf("atualizar ingrediente: %w", traduzirErro(err))
	}
	return nil
}

// Excluir remove um ingrediente.
func (d *PostgresIngredienteDAO) Excluir(ctx context.Context, id int64) error {
	resultado, err := d.db.ExecContext(ctx, `DELETE FROM ingredientes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("excluir ingrediente: %w", err)
	}
	return exigirLinhaAfetada(resultado)
}

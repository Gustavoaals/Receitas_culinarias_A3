package dao

import (
	"context"
	"database/sql"
	"fmt"

	"api-receitas/models"
)

// ReceitaDAO define as operações de persistência de receitas.
type ReceitaDAO interface {
	Criar(ctx context.Context, receita *models.Receita) error
	Listar(ctx context.Context) ([]models.Receita, error)
	BuscarPorID(ctx context.Context, id int64) (models.Receita, error)
	Atualizar(ctx context.Context, receita *models.Receita) error
	Excluir(ctx context.Context, id int64) error
}

// PostgresReceitaDAO implementa ReceitaDAO usando PostgreSQL.
type PostgresReceitaDAO struct {
	db *sql.DB
}

// Garante, em tempo de compilação, que a interface é implementada.
var _ ReceitaDAO = (*PostgresReceitaDAO)(nil)

// NovoPostgresReceitaDAO cria o DAO de receitas.
func NovoPostgresReceitaDAO(db *sql.DB) *PostgresReceitaDAO {
	return &PostgresReceitaDAO{db: db}
}

// Criar insere a receita e preenche o ID e a data de criação.
func (d *PostgresReceitaDAO) Criar(ctx context.Context, r *models.Receita) error {
	const query = `
		INSERT INTO receitas (nome, descricao, tempo_preparo, rendimento)
		VALUES ($1, $2, $3, $4)
		RETURNING id, data_criacao`

	err := d.db.QueryRowContext(ctx, query, r.Nome, r.Descricao, r.TempoPreparo, r.Rendimento).
		Scan(&r.ID, &r.DataCriacao)
	if err != nil {
		return fmt.Errorf("criar receita: %w", err)
	}
	return nil
}

// Listar retorna todas as receitas ordenadas pelo ID.
func (d *PostgresReceitaDAO) Listar(ctx context.Context) ([]models.Receita, error) {
	const query = `
		SELECT id, nome, descricao, tempo_preparo, rendimento, data_criacao
		FROM receitas
		ORDER BY id`

	linhas, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listar receitas: %w", err)
	}
	defer linhas.Close()

	receitas := []models.Receita{} // lista vazia vira [] no JSON, e não null
	for linhas.Next() {
		var r models.Receita
		if err := linhas.Scan(&r.ID, &r.Nome, &r.Descricao, &r.TempoPreparo, &r.Rendimento, &r.DataCriacao); err != nil {
			return nil, fmt.Errorf("ler receita: %w", err)
		}
		receitas = append(receitas, r)
	}
	if err := linhas.Err(); err != nil {
		return nil, fmt.Errorf("listar receitas: %w", err)
	}
	return receitas, nil
}

// BuscarPorID retorna uma receita ou ErrNaoEncontrado.
func (d *PostgresReceitaDAO) BuscarPorID(ctx context.Context, id int64) (models.Receita, error) {
	const query = `
		SELECT id, nome, descricao, tempo_preparo, rendimento, data_criacao
		FROM receitas
		WHERE id = $1`

	var r models.Receita
	err := d.db.QueryRowContext(ctx, query, id).
		Scan(&r.ID, &r.Nome, &r.Descricao, &r.TempoPreparo, &r.Rendimento, &r.DataCriacao)
	if err != nil {
		return models.Receita{}, fmt.Errorf("buscar receita: %w", traduzirErro(err))
	}
	return r, nil
}

// Atualizar substitui os dados editáveis da receita.
func (d *PostgresReceitaDAO) Atualizar(ctx context.Context, r *models.Receita) error {
	const query = `
		UPDATE receitas
		SET nome = $1, descricao = $2, tempo_preparo = $3, rendimento = $4
		WHERE id = $5
		RETURNING data_criacao`

	err := d.db.QueryRowContext(ctx, query, r.Nome, r.Descricao, r.TempoPreparo, r.Rendimento, r.ID).
		Scan(&r.DataCriacao)
	if err != nil {
		return fmt.Errorf("atualizar receita: %w", traduzirErro(err))
	}
	return nil
}

// Excluir remove a receita; os ingredientes são removidos em cascata.
func (d *PostgresReceitaDAO) Excluir(ctx context.Context, id int64) error {
	resultado, err := d.db.ExecContext(ctx, `DELETE FROM receitas WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("excluir receita: %w", err)
	}
	return exigirLinhaAfetada(resultado)
}

package dao

import (
	"context"
	"database/sql"
	"fmt"
)

// APIKeyDAO define a persistência das chaves de API. Os métodos recebem
// apenas o hash: a chave em texto puro nunca chega a esta camada.
type APIKeyDAO interface {
	Criar(ctx context.Context, nome, hash string) (int64, error)
	ExisteAtiva(ctx context.Context, hash string) (bool, error)
}

// PostgresAPIKeyDAO implementa APIKeyDAO usando PostgreSQL.
type PostgresAPIKeyDAO struct {
	db *sql.DB
}

var _ APIKeyDAO = (*PostgresAPIKeyDAO)(nil)

// NovoPostgresAPIKeyDAO cria o DAO de chaves de API.
func NovoPostgresAPIKeyDAO(db *sql.DB) *PostgresAPIKeyDAO {
	return &PostgresAPIKeyDAO{db: db}
}

// Criar grava o hash de uma nova chave e retorna o ID do registro.
func (d *PostgresAPIKeyDAO) Criar(ctx context.Context, nome, hash string) (int64, error) {
	const query = `INSERT INTO api_keys (nome, key_hash) VALUES ($1, $2) RETURNING id`

	var id int64
	if err := d.db.QueryRowContext(ctx, query, nome, hash).Scan(&id); err != nil {
		return 0, fmt.Errorf("criar chave de API: %w", err)
	}
	return id, nil
}

// ExisteAtiva informa se há uma chave ativa com o hash informado.
func (d *PostgresAPIKeyDAO) ExisteAtiva(ctx context.Context, hash string) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM api_keys WHERE key_hash = $1 AND ativa)`

	var existe bool
	if err := d.db.QueryRowContext(ctx, query, hash).Scan(&existe); err != nil {
		return false, fmt.Errorf("consultar chave de API: %w", err)
	}
	return existe, nil
}

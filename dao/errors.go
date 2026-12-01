// Package dao concentra o acesso aos dados. As demais camadas dependem das
// interfaces definidas aqui, e não das implementações em PostgreSQL.
package dao

import (
	"database/sql"
	"errors"
)

// ErrNaoEncontrado indica que o registro solicitado não existe.
var ErrNaoEncontrado = errors.New("registro não encontrado")

// traduzirErro converte sql.ErrNoRows no erro de domínio do pacote.
func traduzirErro(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNaoEncontrado
	}
	return err
}

// exigirLinhaAfetada retorna ErrNaoEncontrado se o comando não alterou nada.
func exigirLinhaAfetada(resultado sql.Result) error {
	linhas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if linhas == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

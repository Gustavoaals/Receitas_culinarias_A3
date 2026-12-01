// Package models define as entidades do domínio.
package models

import "time"

// Receita representa uma receita culinária.
type Receita struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	Descricao    string    `json:"descricao"`
	TempoPreparo int       `json:"tempo_preparo"` // em minutos
	Rendimento   int       `json:"rendimento"`    // em porções
	DataCriacao  time.Time `json:"data_criacao"`
}

// ReceitaInput contém somente os campos que o cliente pode enviar. Assim,
// valores como id e data_criacao não podem ser definidos pela requisição.
type ReceitaInput struct {
	Nome         string `json:"nome"`
	Descricao    string `json:"descricao"`
	TempoPreparo int    `json:"tempo_preparo"`
	Rendimento   int    `json:"rendimento"`
}

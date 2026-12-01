package models

// Ingrediente representa um ingrediente pertencente a uma receita.
type Ingrediente struct {
	ID            int64   `json:"id"`
	ReceitaID     int64   `json:"receita_id"`
	Nome          string  `json:"nome"`
	Quantidade    float64 `json:"quantidade"`
	UnidadeMedida string  `json:"unidade_medida"`
}

// IngredienteInput contém somente os campos que o cliente pode enviar.
// A receita é definida pela URL, na criação, e não muda depois.
type IngredienteInput struct {
	Nome          string  `json:"nome"`
	Quantidade    float64 `json:"quantidade"`
	UnidadeMedida string  `json:"unidade_medida"`
}

package services

import (
	"errors"
	"strings"
	"testing"

	"api-receitas/models"
)

func camposInvalidos(t *testing.T, err error) map[string]string {
	t.Helper()
	if err == nil {
		return nil
	}
	var invalido *ErroValidacao
	if !errors.As(err, &invalido) {
		t.Fatalf("erro inesperado: %v", err)
	}
	return invalido.Campos
}

func TestMontarReceita(t *testing.T) {
	valida := models.ReceitaInput{Nome: "  Bolo  ", TempoPreparo: 30, Rendimento: 4}
	receita, err := montarReceita(valida)
	if err != nil || receita.Nome != "Bolo" {
		t.Fatalf("nome %q, erro %v", receita.Nome, err)
	}

	// O limite é contado em caracteres, como no VARCHAR, e não em bytes.
	valida.Nome = strings.Repeat("ç", 150)
	if _, err := montarReceita(valida); err != nil {
		t.Fatalf("150 caracteres acentuados deveriam ser aceitos: %v", err)
	}

	_, err = montarReceita(models.ReceitaInput{
		Nome:         strings.Repeat("a", 151),
		Descricao:    strings.Repeat("a", 5001),
		TempoPreparo: 0,
		Rendimento:   10001,
	})
	campos := camposInvalidos(t, err)
	for _, campo := range []string{"nome", "descricao", "tempo_preparo", "rendimento"} {
		if campos[campo] == "" {
			t.Errorf("o campo %s deveria ser inválido", campo)
		}
	}
}

func TestMontarIngredienteQuantidade(t *testing.T) {
	casos := map[float64]bool{
		0.01: true, 0.1: true, 2.5: true, 1000: true, 99999999.99: true,
		0: false, -1: false, 0.001: false, 1.234: false, 100000000: false,
	}
	for quantidade, aceita := range casos {
		_, err := montarIngrediente(models.IngredienteInput{Nome: "Sal", Quantidade: quantidade, UnidadeMedida: "g"})
		if (err == nil) != aceita {
			t.Errorf("quantidade %v: aceita=%v, erro=%v", quantidade, aceita, err)
		}
	}
}

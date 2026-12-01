package services

import (
	"context"
	"strconv"
	"strings"

	"api-receitas/dao"
	"api-receitas/models"
)

// Limites aceitos para os campos de um ingrediente. Os limites de quantidade
// correspondem à coluna DECIMAL(10,2).
const (
	maxNomeIngrediente = 100
	maxUnidadeMedida   = 50
	minQuantidade      = 0.01
	maxQuantidade      = 99999999.99
)

// IngredienteService aplica as regras de negócio de ingredientes.
type IngredienteService struct {
	ingredientes dao.IngredienteDAO
	receitas     dao.ReceitaDAO
}

// NovoIngredienteService recebe as interfaces dos DAOs.
func NovoIngredienteService(ingredientes dao.IngredienteDAO, receitas dao.ReceitaDAO) *IngredienteService {
	return &IngredienteService{ingredientes: ingredientes, receitas: receitas}
}

// casasDecimais conta as casas da menor representação decimal do número.
func casasDecimais(valor float64) int {
	_, fracao, _ := strings.Cut(strconv.FormatFloat(valor, 'f', -1, 64), ".")
	return len(fracao)
}

func montarIngrediente(entrada models.IngredienteInput) (models.Ingrediente, error) {
	ingrediente := models.Ingrediente{
		Nome:          strings.TrimSpace(entrada.Nome),
		Quantidade:    entrada.Quantidade,
		UnidadeMedida: strings.TrimSpace(entrada.UnidadeMedida),
	}

	v := validador{}
	v.texto("nome", ingrediente.Nome, true, maxNomeIngrediente)
	v.texto("unidade_medida", ingrediente.UnidadeMedida, true, maxUnidadeMedida)
	switch {
	case ingrediente.Quantidade < minQuantidade || ingrediente.Quantidade > maxQuantidade:
		v["quantidade"] = "deve estar entre 0.01 e 99999999.99"
	case casasDecimais(ingrediente.Quantidade) > 2:
		v["quantidade"] = "deve ter no máximo 2 casas decimais"
	}

	return ingrediente, v.erro()
}

// Criar valida e grava um ingrediente na receita informada.
func (s *IngredienteService) Criar(ctx context.Context, receitaID int64, entrada models.IngredienteInput) (models.Ingrediente, error) {
	ingrediente, err := montarIngrediente(entrada)
	if err != nil {
		return models.Ingrediente{}, err
	}
	ingrediente.ReceitaID = receitaID
	if err := s.ingredientes.Criar(ctx, &ingrediente); err != nil {
		return models.Ingrediente{}, err
	}
	return ingrediente, nil
}

// ListarPorReceita distingue uma receita sem ingredientes (lista vazia) de
// uma receita inexistente (dao.ErrNaoEncontrado).
func (s *IngredienteService) ListarPorReceita(ctx context.Context, receitaID int64) ([]models.Ingrediente, error) {
	if _, err := s.receitas.BuscarPorID(ctx, receitaID); err != nil {
		return nil, err
	}
	return s.ingredientes.ListarPorReceita(ctx, receitaID)
}

// BuscarPorID retorna um ingrediente.
func (s *IngredienteService) BuscarPorID(ctx context.Context, id int64) (models.Ingrediente, error) {
	return s.ingredientes.BuscarPorID(ctx, id)
}

// Atualizar valida e substitui os dados de um ingrediente.
func (s *IngredienteService) Atualizar(ctx context.Context, id int64, entrada models.IngredienteInput) (models.Ingrediente, error) {
	ingrediente, err := montarIngrediente(entrada)
	if err != nil {
		return models.Ingrediente{}, err
	}
	ingrediente.ID = id
	if err := s.ingredientes.Atualizar(ctx, &ingrediente); err != nil {
		return models.Ingrediente{}, err
	}
	return ingrediente, nil
}

// Excluir remove um ingrediente.
func (s *IngredienteService) Excluir(ctx context.Context, id int64) error {
	return s.ingredientes.Excluir(ctx, id)
}

package services

import (
	"context"
	"strings"

	"api-receitas/dao"
	"api-receitas/models"
)

// Limites aceitos para os campos de uma receita.
const (
	maxNomeReceita  = 150
	maxDescricao    = 5000
	maxTempoPreparo = 100000
	maxRendimento   = 10000
)

// ReceitaService aplica as regras de negócio de receitas.
type ReceitaService struct {
	receitas dao.ReceitaDAO
}

// NovoReceitaService recebe a interface do DAO (injeção de dependência).
func NovoReceitaService(receitas dao.ReceitaDAO) *ReceitaService {
	return &ReceitaService{receitas: receitas}
}

// montarReceita normaliza e valida os dados recebidos.
func montarReceita(entrada models.ReceitaInput) (models.Receita, error) {
	receita := models.Receita{
		Nome:         strings.TrimSpace(entrada.Nome),
		Descricao:    strings.TrimSpace(entrada.Descricao),
		TempoPreparo: entrada.TempoPreparo,
		Rendimento:   entrada.Rendimento,
	}

	v := validador{}
	v.texto("nome", receita.Nome, true, maxNomeReceita)
	v.texto("descricao", receita.Descricao, false, maxDescricao)
	v.inteiro("tempo_preparo", receita.TempoPreparo, 1, maxTempoPreparo)
	v.inteiro("rendimento", receita.Rendimento, 1, maxRendimento)

	return receita, v.erro()
}

// Criar valida e grava uma nova receita.
func (s *ReceitaService) Criar(ctx context.Context, entrada models.ReceitaInput) (models.Receita, error) {
	receita, err := montarReceita(entrada)
	if err != nil {
		return models.Receita{}, err
	}
	if err := s.receitas.Criar(ctx, &receita); err != nil {
		return models.Receita{}, err
	}
	return receita, nil
}

// Listar retorna todas as receitas.
func (s *ReceitaService) Listar(ctx context.Context) ([]models.Receita, error) {
	return s.receitas.Listar(ctx)
}

// BuscarPorID retorna uma receita.
func (s *ReceitaService) BuscarPorID(ctx context.Context, id int64) (models.Receita, error) {
	return s.receitas.BuscarPorID(ctx, id)
}

// Atualizar valida e substitui os dados de uma receita.
func (s *ReceitaService) Atualizar(ctx context.Context, id int64, entrada models.ReceitaInput) (models.Receita, error) {
	receita, err := montarReceita(entrada)
	if err != nil {
		return models.Receita{}, err
	}
	receita.ID = id
	if err := s.receitas.Atualizar(ctx, &receita); err != nil {
		return models.Receita{}, err
	}
	return receita, nil
}

// Excluir remove uma receita.
func (s *ReceitaService) Excluir(ctx context.Context, id int64) error {
	return s.receitas.Excluir(ctx, id)
}

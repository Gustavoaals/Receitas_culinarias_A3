// Package services contém as regras de negócio e a validação dos dados.
package services

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErroValidacao reúne as mensagens de erro de cada campo inválido.
type ErroValidacao struct {
	Campos map[string]string
}

// Error implementa a interface error.
func (e *ErroValidacao) Error() string {
	return "dados inválidos"
}

type validador map[string]string

// texto verifica obrigatoriedade, tamanho máximo (em caracteres) e o
// caractere nulo, que o PostgreSQL não aceita em colunas de texto.
func (v validador) texto(campo, valor string, obrigatorio bool, maximo int) {
	switch {
	case obrigatorio && valor == "":
		v[campo] = "é obrigatório"
	case utf8.RuneCountInString(valor) > maximo:
		v[campo] = fmt.Sprintf("deve ter no máximo %d caracteres", maximo)
	case strings.ContainsRune(valor, 0):
		v[campo] = "contém um caractere inválido"
	}
}

func (v validador) inteiro(campo string, valor, minimo, maximo int) {
	if valor < minimo || valor > maximo {
		v[campo] = fmt.Sprintf("deve ser um número inteiro entre %d e %d", minimo, maximo)
	}
}

func (v validador) erro() error {
	if len(v) == 0 {
		return nil
	}
	return &ErroValidacao{Campos: v}
}

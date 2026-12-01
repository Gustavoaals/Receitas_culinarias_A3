# API de Gerenciamento de Receitas Culinárias

Projeto acadêmico desenvolvido em Go para gerenciar receitas culinárias e seus ingredientes por meio de uma API REST. Os dados são armazenados em um banco PostgreSQL e o acesso às rotas é protegido por autenticação com API Key.

## Tecnologias utilizadas

- Go
- PostgreSQL
- `net/http` para criação do servidor e das rotas HTTP
- `database/sql` para comunicação com o banco
- `encoding/json` para trabalhar com JSON
- `github.com/lib/pq` como driver do PostgreSQL
- Autenticação por API Key com hash SHA-256

## Organização do projeto

O projeto foi organizado em camadas para separar as responsabilidades e facilitar a manutenção do código.

```text
receitas/
├── cmd/
│   └── gerar-apikey/
├── config/
├── dao/
├── database/
│   └── schema.sql
├── handlers/
├── middleware/
├── models/
├── routes/
├── services/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
├── README.md
└── requests.http
```

### Responsabilidade de cada pasta

- `cmd/`: contém o comando utilizado para gerar as chaves de acesso.
- `config/`: configurações e conexão com o banco de dados.
- `dao/`: operações de comunicação com o PostgreSQL.
- `database/`: arquivo SQL responsável pela criação das tabelas.
- `handlers/`: recebe as requisições e monta as respostas da API.
- `middleware/`: autenticação, segurança e registro das requisições.
- `models/`: estruturas das entidades do sistema.
- `routes/`: definição dos caminhos e métodos da API.
- `services/`: validações e regras de negócio.

O projeto utiliza o padrão DAO para separar as operações do banco de dados das demais partes da aplicação. Também utiliza interfaces nos serviços, facilitando a realização dos testes.

## Modelo de dados

O banco possui três tabelas principais:

- `receitas`: armazena os dados das receitas.
- `ingredientes`: armazena os ingredientes relacionados às receitas.
- `api_keys`: armazena os dados das chaves de acesso, incluindo seus hashes e situação.

Uma receita pode possuir vários ingredientes. O relacionamento é de um para muitos (1\:N).

Quando uma receita é excluída, seus ingredientes também são removidos por meio da regra `ON DELETE CASCADE`.

## Instalação e execução

### 1. Pré-requisitos

É necessário ter instalado:

- Go 1.23 ou superior.
- PostgreSQL 12 ou superior.
- Cliente `psql`.

Para verificar as instalações:

```bash
go version
psql --version
```

### 2. Baixar as dependências

Dentro da pasta do projeto, execute:

```bash
go mod download
```

### 3. Criar o banco de dados

Entre no PostgreSQL:

```bash
psql postgres
```

Crie o usuário e o banco:

```sql
CREATE USER receitas_app WITH PASSWORD 'sua_senha';
CREATE DATABASE receitas OWNER receitas_app;
```

Depois saia do PostgreSQL:

```sql
\q
```

### 4. Configurar as variáveis de ambiente

Na pasta do projeto, crie o arquivo `.env` a partir do exemplo:

```bash
cp .env.example .env
```

Edite o arquivo `.env` e configure os dados de conexão:

```env
DATABASE_URL="postgres://receitas_app:sua_senha@localhost:5432/receitas?sslmode=disable"
HOST="127.0.0.1"
PORT="8080"
API_KEY=""
```

Substitua `sua_senha` pela senha definida na criação do usuário.

O projeto não carrega o arquivo `.env` automaticamente. Por isso, é necessário carregar as variáveis no terminal antes de executar os comandos:

```bash
set -a
source .env
set +a
```

Sempre que abrir um novo terminal, repita esse procedimento.

### 5. Criar as tabelas

Com o PostgreSQL em execução e as variáveis carregadas, execute:

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql
```

Esse comando cria as tabelas necessárias para o funcionamento da API.

Execute em um banco vazio.

### 6. Gerar a chave de acesso

Para gerar uma API Key, execute:

```bash
go run ./cmd/gerar-apikey -nome "meu-cliente"
```

O sistema irá gerar uma chave de acesso que começa com `rc_`.

Copie a chave apresentada no terminal e coloque no campo `API_KEY` do arquivo `.env`.

A chave é exibida somente uma vez. O banco armazena apenas seu hash SHA-256.

Depois de atualizar o arquivo, carregue as variáveis novamente:

```bash
set -a
source .env
set +a
```

### 7. Executar a API

Para iniciar o servidor:

```bash
go run .
```

A API ficará disponível em:

```text
http://127.0.0.1:8080
```

Para encerrar o servidor, pressione `Ctrl + C`.

## Rotas disponíveis

Todas as rotas, com exceção de `/health`, precisam de autenticação.

O cabeçalho utilizado é:

```text
X-API-Key: sua_chave
```

### Receitas

| Método | Rota             | Descrição            |
| ------ | ---------------- | -------------------- |
| GET    | `/receitas`      | Lista as receitas    |
| POST   | `/receitas`      | Cadastra uma receita |
| GET    | `/receitas/{id}` | Busca uma receita    |
| PUT    | `/receitas/{id}` | Atualiza uma receita |
| DELETE | `/receitas/{id}` | Exclui uma receita   |

### Ingredientes

| Método | Rota                          | Descrição                            |
| ------ | ----------------------------- | ------------------------------------ |
| GET    | `/receitas/{id}/ingredientes` | Lista os ingredientes de uma receita |
| POST   | `/receitas/{id}/ingredientes` | Cadastra um ingrediente              |
| GET    | `/ingredientes/{id}`          | Busca um ingrediente                 |
| PUT    | `/ingredientes/{id}`          | Atualiza um ingrediente              |
| DELETE | `/ingredientes/{id}`          | Exclui um ingrediente                |

### Saúde da aplicação

| Método | Rota      | Descrição                                    |
| ------ | --------- | -------------------------------------------- |
| GET    | `/health` | Verifica a disponibilidade da API e do banco |

## Exemplos de utilização

### Cadastrar uma receita

Requisição:

```http
POST /receitas
Content-Type: application/json
X-API-Key: sua_chave
```

Corpo:

```json
{
  "nome": "Bolo de cenoura",
  "descricao": "Com cobertura de chocolate",
  "tempo_preparo": 60,
  "rendimento": 12
}
```

### Cadastrar um ingrediente

Requisição:

```http
POST /receitas/1/ingredientes
Content-Type: application/json
X-API-Key: sua_chave
```

Corpo:

```json
{
  "nome": "Farinha de trigo",
  "quantidade": 2.5,
  "unidade_medida": "xícaras"
}
```

## Testes da API

Os testes das rotas podem ser realizados utilizando o arquivo `requests.http`, disponível na pasta principal do projeto.

Para utilizá-lo:

1. Abra o projeto no VS Code.
2. Instale a extensão REST Client.
3. Inicie a API.
4. Configure a API Key no ambiente utilizado pelo arquivo.
5. Abra o `requests.http` e execute as requisições pelo botão Send Request.

O arquivo contém testes de sucesso e de erro, incluindo situações de autenticação, dados inválidos, recursos inexistentes e exclusão em cascata.

### Testes automatizados

Para executar os testes automatizados, utilize:

```bash
go test ./...
```

Outros comandos úteis:

```bash
go vet ./...
gofmt -l .
```

Os testes de integração com PostgreSQL podem ser executados configurando a variável `TEST_DATABASE_URL`:

```bash
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./...
```

## Segurança

Algumas medidas foram implementadas para proteger a aplicação:

- Autenticação das rotas por API Key.
- Armazenamento do hash SHA-256 das chaves, em vez da chave original.
- Utilização de consultas SQL parametrizadas.
- Validação dos dados recebidos pela API.
- Limitação do tamanho dos corpos das requisições.
- Arquivo `.env` protegido pelo `.gitignore`.
- Registro das requisições por middleware.

## Observações

Este projeto foi desenvolvido com finalidade acadêmica e tem como objetivo colocar em prática os conceitos de desenvolvimento de APIs REST, banco de dados, organização em camadas, padrão DAO, autenticação e validação de dados.

A aplicação não possui interface gráfica, pois o foco do trabalho é o desenvolvimento do back-end. As operações podem ser realizadas por meio das requisições HTTP disponibilizadas no arquivo `requests.http`.

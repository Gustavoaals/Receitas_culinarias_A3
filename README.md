# API de Gerenciamento de Receitas Culinárias

API REST acadêmica para cadastrar receitas e seus ingredientes, escrita em Go com `net/http` e PostgreSQL, protegida por API key.

## Tecnologias

- Go (`net/http`, `database/sql`, `encoding/json`), sem frameworks web
- PostgreSQL
- [`github.com/lib/pq`](https://github.com/lib/pq): somente o driver do PostgreSQL para o `database/sql`
- Autenticação por API key, armazenada como hash SHA-256

## Arquitetura

```
Requisição HTTP
   -> routes       (método + caminho)
   -> middleware   (log, segurança e API key)
   -> handlers     (HTTP e JSON)
   -> services     (validação e regras de negócio)
   -> dao          (interfaces + SQL parametrizado)
   -> PostgreSQL
```

| Caminho | Responsabilidade |
|---|---|
| `main.go` | Monta as camadas e inicia o servidor |
| `config/` | Variáveis de ambiente e conexão com o banco |
| `models/` | Entidades `Receita` e `Ingrediente` |
| `routes/` | Registro das rotas |
| `middleware/` | API key, cabeçalhos de segurança, log e recuperação de panic |
| `handlers/` | Tratamento das requisições e respostas HTTP |
| `services/` | Validação e regras de negócio |
| `dao/` | Interfaces DAO e implementações em PostgreSQL |
| `database/schema.sql` | Criação das tabelas |
| `cmd/gerar-apikey/` | Comando que gera uma API key |

Os services recebem as **interfaces** `ReceitaDAO` e `IngredienteDAO`, e o middleware depende de uma interface de validação de chaves. Por isso os testes de rotas funcionam com implementações falsas, sem banco.

### Modelo de dados

- `receitas` 1 : N `ingredientes` (excluir a receita exclui os ingredientes, por `ON DELETE CASCADE`)
- `api_keys`: nome, hash da chave, situação (ativa ou revogada) e data de criação

## Instalação e execução

Os comandos de terminal abaixo são para macOS e Linux. Para Windows, há uma observação nos passos que mudam.

### 1. Pré-requisitos

- Go 1.23 ou superior (prefira uma versão que ainda receba correções de segurança)
- PostgreSQL 12 ou superior, em execução, com o cliente `psql`

```bash
go version
psql --version
```

### 2. Dependências

Dentro da pasta do projeto:

```bash
go mod download
```

### 3. Criar o usuário e o banco

Entre no `psql` como administrador:

| Sistema | Comando usual |
|---|---|
| macOS (Homebrew ou Postgres.app) | `psql postgres` |
| Linux | `sudo -u postgres psql` |
| Windows | `psql -U postgres` |

Execute, trocando `troque_esta_senha` por uma senha sua:

```sql
CREATE USER receitas_app WITH PASSWORD 'troque_esta_senha';
CREATE DATABASE receitas OWNER receitas_app;
\q
```

### 4. Configurar o `.env`

```bash
cp .env.example .env
```

Edite o `.env` e coloque em `DATABASE_URL` a senha escolhida no passo anterior. Se a senha tiver caracteres especiais, codifique-os (`@` → `%40`, `#` → `%23`, `/` → `%2F`).

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `DATABASE_URL` | sim | | URL de conexão com o PostgreSQL |
| `HOST` | não | `127.0.0.1` | Interface do servidor (`0.0.0.0` aceita conexões da rede) |
| `PORT` | não | `8080` | Porta HTTP |
| `API_KEY` | não | | Lida somente pelo `requests.http` |

**A aplicação Go não lê o arquivo `.env` sozinha.** Carregue as variáveis em cada terminal que for usar:

```bash
set -a; source .env; set +a
```

No Windows (PowerShell), defina a variável diretamente:

```powershell
$env:DATABASE_URL = "postgres://receitas_app:troque_esta_senha@localhost:5432/receitas?sslmode=disable"
```

### 5. Criar as tabelas

Use um banco vazio. O script roda em uma transação e deve ser executado uma única vez.

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql
```

No PowerShell, use `$env:DATABASE_URL` no lugar de `$DATABASE_URL`.

Se você já tinha criado tabelas com o SQL antigo do projeto, use um banco novo. Apagar as tabelas antigas também apaga os dados delas.

### 6. Gerar a API key

```bash
go run ./cmd/gerar-apikey -nome "meu-cliente"
```

O comando gera uma chave com 256 bits aleatórios (prefixo `rc_`), grava **somente o hash SHA-256** no banco e mostra a chave **uma única vez**. Copie-a para `API_KEY` no `.env`. Se perdê-la, gere outra.

Depois de editar o `.env`, carregue-o novamente (passo 4) para usar `$API_KEY` no `curl`.

Para listar e revogar chaves:

```bash
psql "$DATABASE_URL" -c "SELECT id, nome, ativa, criada_em FROM api_keys ORDER BY id;"
psql "$DATABASE_URL" -c "UPDATE api_keys SET ativa = FALSE WHERE id = 1;"
```

### 7. Executar

```bash
go run .
```

Saída esperada: `API disponível em http://127.0.0.1:8080`. Para encerrar, use `Ctrl+C`.

Para compilar um executável:

```bash
go build -o api-receitas .
./api-receitas
```

### 8. Conferir

Em outro terminal, com o `.env` carregado:

```bash
curl http://localhost:8080/health
curl -H "X-API-Key: $API_KEY" http://localhost:8080/receitas
```

Respostas esperadas em um banco novo: `{"status":"ok"}` e `[]`.

No PowerShell, use `curl.exe` e `$env:API_KEY`.

## Documentação da API

URL base: `http://localhost:8080`

### Autenticação

Todas as requisições, exceto `GET /health`, exigem o cabeçalho:

```
X-API-Key: <sua chave>
```

Sem chave, com chave errada ou revogada, a resposta é `401`. Isso vale também para caminhos inexistentes.

### Rotas

| Método | Caminho | Descrição | Sucesso | Erros específicos |
|---|---|---|---|---|
| GET | `/health` | Situação da API e do banco (pública) | 200 | 503 |
| GET | `/receitas` | Lista as receitas | 200 | |
| POST | `/receitas` | Cria uma receita | 201 | 400, 413, 415 |
| GET | `/receitas/{id}` | Busca uma receita | 200 | 400, 404 |
| PUT | `/receitas/{id}` | Substitui uma receita | 200 | 400, 404, 413, 415 |
| DELETE | `/receitas/{id}` | Exclui a receita e seus ingredientes | 204 | 400, 404 |
| GET | `/receitas/{id}/ingredientes` | Lista os ingredientes da receita | 200 | 400, 404 |
| POST | `/receitas/{id}/ingredientes` | Adiciona um ingrediente | 201 | 400, 404, 413, 415 |
| GET | `/ingredientes/{id}` | Busca um ingrediente | 200 | 400, 404 |
| PUT | `/ingredientes/{id}` | Substitui um ingrediente | 200 | 400, 404, 413, 415 |
| DELETE | `/ingredientes/{id}` | Exclui um ingrediente | 204 | 400, 404 |

Todas as rotas protegidas também podem responder `401` e `500`. Um método não aceito pela rota resulta em `405`, com o cabeçalho `Allow`.

### Receita

Corpo de `POST` e `PUT`:

```json
{
  "nome": "Bolo de cenoura",
  "descricao": "Com cobertura de chocolate",
  "tempo_preparo": 60,
  "rendimento": 12
}
```

| Campo | Tipo | Regra |
|---|---|---|
| `nome` | texto | obrigatório, até 150 caracteres |
| `descricao` | texto | opcional, até 5000 caracteres |
| `tempo_preparo` | inteiro | em minutos, de 1 a 100000 |
| `rendimento` | inteiro | em porções, de 1 a 10000 |

Resposta (`201 Created`, com o cabeçalho `Location: /receitas/1`):

```json
{
  "id": 1,
  "nome": "Bolo de cenoura",
  "descricao": "Com cobertura de chocolate",
  "tempo_preparo": 60,
  "rendimento": 12,
  "data_criacao": "2026-01-15T14:30:00.123456-03:00"
}
```

`GET /receitas` retorna um array com objetos nesse formato, ordenados pelo `id`.

### Ingrediente

Corpo de `POST /receitas/{id}/ingredientes` e de `PUT /ingredientes/{id}`:

```json
{
  "nome": "Farinha de trigo",
  "quantidade": 2.5,
  "unidade_medida": "xícaras"
}
```

| Campo | Tipo | Regra |
|---|---|---|
| `nome` | texto | obrigatório, até 100 caracteres |
| `quantidade` | número | de 0.01 a 99999999.99, com até 2 casas decimais |
| `unidade_medida` | texto | obrigatório, até 50 caracteres |

Resposta:

```json
{
  "id": 1,
  "receita_id": 1,
  "nome": "Farinha de trigo",
  "quantidade": 2.5,
  "unidade_medida": "xícaras"
}
```

### Regras gerais

- Envie `Content-Type: application/json`.
- O corpo deve ser um único objeto JSON de até 1 MiB.
- Campos desconhecidos são recusados. Não envie `id`, `data_criacao` nem `receita_id`.
- `PUT` substitui o recurso: envie todos os campos. Se `descricao` for omitida, ficará vazia.
- Espaços no início e no fim dos textos são removidos.
- O `id` da URL deve ser um inteiro positivo de até 2147483647.
- Um ingrediente não pode ser transferido para outra receita.

### Erros

```json
{ "erro": "receita não encontrada" }
```

Erros de validação detalham cada campo:

```json
{
  "erro": "dados inválidos",
  "campos": {
    "nome": "é obrigatório",
    "rendimento": "deve ser um número inteiro entre 1 e 10000"
  }
}
```

| Status | Significado |
|---|---|
| 200 / 201 / 204 | Sucesso, recurso criado, sucesso sem corpo |
| 400 | ID, JSON ou dados inválidos |
| 401 | API key ausente, inválida ou revogada |
| 404 | Recurso ou rota inexistente |
| 405 | Método não permitido |
| 413 | Corpo maior que 1 MiB |
| 415 | `Content-Type` diferente de `application/json` |
| 500 | Erro interno (os detalhes ficam somente no log do servidor) |
| 503 | Banco indisponível, em `/health` |

## Testes

### Testes manuais (`requests.http`)

1. Instale a extensão **REST Client** no VS Code.
2. Inicie a API e preencha `API_KEY` no `.env`, na mesma pasta do `requests.http`.
3. Clique em **Send Request** em cada requisição, de cima para baixo.

O número entre colchetes no título é o status esperado. O arquivo usa a sintaxe do REST Client para variáveis.

### Testes automatizados

Não precisam de banco (o teste de integração é ignorado):

```bash
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` não deve listar nenhum arquivo.

Para incluir os testes de integração com PostgreSQL:

```bash
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./...
```

Eles criam um schema temporário (`teste_...`), aplicam o `schema.sql` e o removem ao final. As tabelas da aplicação não são alteradas. O usuário precisa poder criar schemas, o que vale para o dono do banco criado no passo 3. Mesmo assim, use um banco de desenvolvimento.

## Segurança

- **SQL parametrizado:** os valores do cliente são enviados com `$1`, `$2`... e nunca concatenados ao SQL.
- **API keys:** somente o hash SHA-256 é gravado, e o banco tem uma restrição que recusa texto fora desse formato. O SHA-256 é adequado porque a chave é aleatória e longa; ele não serviria para senhas de usuários.
- **Segredos:** `.env` está no `.gitignore`; apenas o `.env.example`, com valores fictícios, é versionado.
- **Logs:** registram método, caminho, status e duração, sem cabeçalhos nem corpos.
- **Entrada:** limite de tamanho, decodificação estrita e validação de todos os campos.
- **Servidor:** timeouts, limite de cabeçalhos e acesso apenas local por padrão.

### Limitações conhecidas

- Não há HTTPS embutido. Para expor a API na rede, use um proxy com TLS, porque a chave não deve trafegar em HTTP.
- Não há limite de requisições (*rate limiting*), paginação nem níveis de permissão: toda chave ativa acessa tudo.

## Solução de problemas

| Mensagem ou sintoma | Solução |
|---|---|
| `DATABASE_URL não está definida` | Carregue o `.env` no terminal (passo 4) |
| `password authentication failed` | Confira a senha na `DATABASE_URL` |
| `SSL is not enabled on the server` | Em banco local, adicione `?sslmode=disable` |
| `connection refused` | Verifique se o PostgreSQL está em execução e qual é a porta |
| `relation "api_keys" does not exist` (no log, com resposta 500, ou ao gerar a chave) | Execute o `schema.sql` no mesmo banco da `DATABASE_URL` |
| `relation "receitas" already exists` | O banco não está vazio; use um banco novo |
| `address already in use` | Troque o `PORT` (e o `@baseUrl` no `requests.http`) |
| Todas as respostas são `401` | Gere uma chave neste banco e confira o cabeçalho `X-API-Key` |

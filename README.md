# goBlog

API REST para gerenciamento de publicações, desenvolvida utilizando Go, Fiber, PostgreSQL e Redis.

O goBlog é um projeto desenvolvido exclusivamente para fins de aprendizado, sendo meu primeiro projeto utilizando Go e o framework Fiber.

O objetivo é explorar conceitos de desenvolvimento backend, autenticação, autorização, persistência de dados, gerenciamento de tokens JWT, migrations e containerização.

## Tecnologias utilizadas

- Go
- Fiber v3
- PostgreSQL 18
- Redis
- JWT (JSON Web Token)
- pgx
- Docker
- Docker Compose
- golang-migrate
- bcrypt
- go-playground/validator
- Git

## Funcionalidades

### Autenticação e usuários

- Cadastro de usuários.
- Login utilizando e-mail e senha.
- Armazenamento seguro de senhas utilizando bcrypt.
- Geração de access token e refresh token.
- Renovação de access token.
- Revogação de refresh token utilizando Redis.
- Verificação de autenticação.
- Validação de dados de entrada.
- Verificação de duplicidade de e-mail e username.

### Gerenciamento de publicações

- Criação de publicações autenticadas.
- Listagem pública de publicações.
- Paginação de resultados.
- Consulta de publicação por ID.
- Exclusão de publicações.
- Verificação de propriedade antes da exclusão.
- Identificação do autor através do JWT.

### Banco de dados

- Persistência utilizando PostgreSQL.
- Gerenciamento de conexões utilizando pgxpool.
- Migrations automáticas com golang-migrate.
- Relacionamento entre usuários e publicações.
- Exclusão em cascata das publicações ao excluir um usuário.
- Consultas SQL parametrizadas.

### Redis

- Armazenamento de refresh tokens revogados.
- Verificação de revogação durante a renovação de tokens.
- Expiração automática dos registros de revogação.
- Autenticação por senha.

## Arquitetura

O projeto utiliza uma arquitetura modular, com separação de responsabilidades entre as diferentes camadas.

- **Handler:** gerenciamento das requisições e respostas HTTP.
- **Repository:** comunicação com o banco de dados.
- **Service:** regras de negócio, autenticação e manipulação de tokens.
- **Middleware:** proteção de rotas autenticadas.
- **Validator:** validação dos dados recebidos.
- **Database:** configuração das conexões e execução das migrations.
- **Pagination:** gerenciamento da paginação.
- **Routes:** definição e organização das rotas.

### Fluxo de uma requisição autenticada

```text
Client
  |
  v
Fiber Router
  |
  v
JWT Middleware
  |
  v
Handler
  |
  v
Service
  |
  v
Repository
  |
  v
PostgreSQL
```

O Redis é utilizado no fluxo de revogação e verificação de refresh tokens.

## Estrutura do projeto

```text
goBlog/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── database/
│   │   ├── migration.go
│   │   ├── postgres.go
│   │   └── redis.go
│   ├── handler/
│   │   ├── blog.go
│   │   └── user.go
│   ├── migrations/
│   │   ├── 000001_create_users.up.sql
│   │   └── 000002_create_blogs.up.sql
│   ├── model/
│   │   └── user.go
│   ├── pagination/
│   │   └── blog_pagination.go
│   ├── repository/
│   │   ├── blog_repository.go
│   │   └── user_repository.go
│   ├── routes/
│   │   └── routes.go
│   ├── service/
│   │   ├── jwt_service.go
│   │   └── service.go
│   └── validator/
│       └── validator.go
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

## Autenticação JWT

O projeto utiliza JWT com o algoritmo HS256 para autenticação.

São utilizados dois tipos de tokens:

| Token | Validade | Finalidade |
|---|---|---|
| Access Token | 15 minutos | Acesso às rotas protegidas |
| Refresh Token | 7 dias | Renovação do access token |

### Access Token

Utilizado para acessar endpoints protegidos.

Deve ser enviado no cabeçalho HTTP:

```http
Authorization: Bearer <access_token>
```

### Refresh Token

Utilizado para gerar um novo access token sem a necessidade de realizar login novamente.

O refresh token possui um identificador único (UUID) e um issuer, utilizados no processo de revogação.

### Revogação de tokens

O logout realiza a revogação do refresh token utilizando Redis.

O registro de revogação permanece armazenado até o término da validade do token.

A revogação impede a utilização do refresh token para gerar novos access tokens.

Os access tokens já emitidos permanecem válidos até sua expiração.

## Endpoints

### Autenticação

| Método | Endpoint | Autenticação |
|---|---|---|
| POST | `/api/v1/auth/register` | Não |
| POST | `/api/v1/auth/login` | Não |
| POST | `/api/v1/auth/refresh` | Não |
| POST | `/api/v1/auth/logout` | Sim |
| GET | `/api/v1/auth/is-authenticated` | Sim |

### Publicações

| Método | Endpoint | Autenticação |
|---|---|---|
| POST | `/api/v1/blog/create` | Sim |
| GET | `/api/v1/blog/list` | Não |
| GET | `/api/v1/blog/:id/detail` | Não |
| DELETE | `/api/v1/blog/:id/delete` | Sim |

## Exemplos de requisições

### Cadastro de usuário

**POST** `/api/v1/auth/register`

```json
{
  "username": "usuario123",
  "email": "usuario@example.com",
  "password": "password123",
  "confirm_password": "password123"
}
```

Resposta:

```json
{
  "message": "account created successfully"
}
```

### Login

**POST** `/api/v1/auth/login`

```json
{
  "email": "usuario@example.com",
  "password": "password123"
}
```

Resposta:

```json
{
  "access_token": "access_token",
  "refresh_token": "refresh_token",
  "token_type": "Bearer"
}
```

### Renovação de access token

**POST** `/api/v1/auth/refresh`

```json
{
  "refresh_token": "refresh_token"
}
```

Resposta:

```json
{
  "access_token": "new_access_token"
}
```

### Logout

**POST** `/api/v1/auth/logout`

Headers:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

Body:

```json
{
  "refresh_token": "refresh_token"
}
```

Resposta:

```http
204 No Content
```

### Verificação de autenticação

**GET** `/api/v1/auth/is-authenticated`

Headers:

```http
Authorization: Bearer <access_token>
```

Resposta:

```json
{
  "message": "you are authenticated"
}
```

### Criar publicação

**POST** `/api/v1/blog/create`

Headers:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

Body:

```json
{
  "title": "Minha primeira publicação",
  "content": "Conteúdo da publicação."
}
```

O autor é identificado automaticamente através do access token.

Resposta:

```json
{
  "message": "blog created successfully",
  "blog": {
    "ID": 1,
    "Title": "Minha primeira publicação",
    "Content": "Conteúdo da publicação.",
    "Author": 1,
    "AuthorUsername": "",
    "CreatedAt": "2026-01-01T12:00:00Z"
  }
}
```

### Listar publicações

**GET** `/api/v1/blog/list`

Parâmetros opcionais:

| Parâmetro | Padrão | Descrição |
|---|---|---|
| page | 1 | Número da página |
| limit | 10 | Quantidade de publicações por página |

O limite máximo permitido é de 100 publicações por página.

Exemplo:

```http
GET /api/v1/blog/list?page=1&limit=10
```

A resposta contém as publicações e os links de navegação entre páginas.

### Consultar publicação

**GET** `/api/v1/blog/:id/detail`

Exemplo:

```http
GET /api/v1/blog/1/detail
```

### Excluir publicação

**DELETE** `/api/v1/blog/:id/delete`

Headers:

```http
Authorization: Bearer <access_token>
```

Somente o proprietário da publicação pode excluí-la.

Resposta:

```http
204 No Content
```

## Validações

### Usuários

| Campo | Regras |
|---|---|
| username | Obrigatório, mínimo de 10 e máximo de 150 caracteres |
| email | Obrigatório, formato de e-mail válido |
| password | Obrigatório, mínimo de 8 e máximo de 72 caracteres |
| confirm_password | Obrigatório, deve corresponder à senha |

### Publicações

| Campo | Regras |
|---|---|
| title | Obrigatório, máximo de 150 caracteres |
| content | Obrigatório, máximo de 500 caracteres |

### Paginação

- A página deve ser maior ou igual a 1.
- O limite deve ser maior ou igual a 1.
- O limite máximo é de 100 resultados.

## Banco de dados

### Tabela users

| Coluna | Tipo | Restrições |
|---|---|---|
| id | BIGSERIAL | PRIMARY KEY |
| username | VARCHAR(150) | NOT NULL, UNIQUE |
| email | VARCHAR(250) | NOT NULL, UNIQUE |
| password | VARCHAR(250) | NOT NULL |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |

### Tabela blogs

| Coluna | Tipo | Restrições |
|---|---|---|
| id | BIGSERIAL | PRIMARY KEY |
| title | VARCHAR(150) | NOT NULL |
| content | VARCHAR(500) | NOT NULL |
| author | INT | FOREIGN KEY, NOT NULL |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |

### Relacionamento

Um usuário pode possuir várias publicações.

Cada publicação pertence a um único usuário.

```text
users (1) ─────────── (N) blogs
```

A chave estrangeira utiliza `ON DELETE CASCADE`.

## Segurança

O projeto implementa:

- Hash de senhas com bcrypt.
- Autenticação utilizando JWT.
- Separação entre access token e refresh token.
- Validação do tipo de token.
- Verificação de assinatura JWT.
- Revogação de refresh tokens com Redis.
- Expiração de tokens.
- Consultas SQL parametrizadas.
- Validação dos dados recebidos.
- Verificação de propriedade das publicações.
- Restrições de unicidade no banco de dados.
- Autenticação por senha no Redis.

## Configuração do ambiente

### Pré-requisitos

- Git
- Docker
- Docker Compose

### Clonando o repositório

```bash
git clone https://github.com/bn-lima/goBlog.git
```

```bash
cd goBlog
```

### Variáveis de ambiente

Crie um arquivo `.env` na raiz do projeto:

```env
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_postgres_password
POSTGRES_DB=go_blog_db
POSTGRES_HOST=db
POSTGRES_PORT=5432

REDIS_PASSWORD=your_redis_password

JWT_SECRET=your_jwt_secret
```

Substitua os valores de senha e segredo por valores seguros.

O arquivo `.env` não deve ser versionado.

## Executando o projeto

### Com Docker Compose

Após configurar o arquivo `.env`, execute:

```bash
docker compose up --build -d
```

A API estará disponível em:

```text
http://localhost:3000
```

Os serviços serão iniciados utilizando Docker Compose:

- API Go com Fiber.
- PostgreSQL.
- Redis.

As migrations são executadas automaticamente durante a inicialização da aplicação.

### Consultar logs

```bash
docker compose logs -f
```

### Consultar logs da API

```bash
docker compose logs -f api
```

### Encerrar os containers

```bash
docker compose down
```

### Reconstruir os containers

```bash
docker compose up --build -d
```

## Migrations

O projeto utiliza golang-migrate para gerenciamento das migrations.

As migrations são executadas automaticamente durante a inicialização da API.

Atualmente, são responsáveis pela criação das tabelas:

- `users`
- `blogs`

## Docker

O projeto utiliza um Dockerfile multi-stage para separar o processo de compilação do ambiente de execução.

### Build stage

- Instalação das dependências Go.
- Compilação da aplicação.
- Geração do executável.

### Runtime stage

- Utilização de uma imagem Alpine.
- Execução do binário compilado.
- Disponibilização dos arquivos de migrations.

## Códigos HTTP

| Código | Descrição |
|---|---|
| 200 | Requisição realizada com sucesso |
| 201 | Recurso criado |
| 204 | Operação concluída sem conteúdo |
| 400 | Requisição inválida |
| 401 | Não autenticado |
| 403 | Acesso negado |
| 404 | Recurso não encontrado |
| 409 | Conflito de dados |
| 500 | Erro interno do servidor |

## Objetivos de aprendizado

Este projeto foi desenvolvido para praticar:

- Fundamentos da linguagem Go.
- Desenvolvimento de APIs REST com Fiber.
- Organização e modularização de projetos backend.
- Autenticação e autorização com JWT.
- Gerenciamento de access e refresh tokens.
- Revogação de tokens com Redis.
- Integração com PostgreSQL.
- Gerenciamento de conexões com pgxpool.
- Migrations de banco de dados.
- Validação de dados.
- Tratamento de erros.
- Containerização com Docker.
- Gerenciamento de serviços com Docker Compose.



## Autor

Bruno Vinicius Nascimento Lima

- LinkedIn: [Bruno Vinicius Nascimento Lima](https://www.linkedin.com/in/bruno-vn-lima/)

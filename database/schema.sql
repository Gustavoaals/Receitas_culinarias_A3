-- Schema da API de Receitas Culinárias (PostgreSQL 12 ou superior).
-- Execute uma única vez em um banco VAZIO:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql

BEGIN;

-- Tabela de receitas
CREATE TABLE receitas (
    id            SERIAL PRIMARY KEY,
    nome          VARCHAR(150) NOT NULL CHECK (btrim(nome) <> ''),
    descricao     TEXT         NOT NULL DEFAULT '',
    tempo_preparo INTEGER      NOT NULL CHECK (tempo_preparo > 0), -- em minutos
    rendimento    INTEGER      NOT NULL CHECK (rendimento > 0),    -- em porções
    data_criacao  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Tabela de ingredientes (cada ingrediente pertence a uma receita)
CREATE TABLE ingredientes (
    id             SERIAL PRIMARY KEY,
    receita_id     INTEGER       NOT NULL,
    nome           VARCHAR(100)  NOT NULL CHECK (btrim(nome) <> ''),
    quantidade     DECIMAL(10,2) NOT NULL CHECK (quantidade > 0),
    unidade_medida VARCHAR(50)   NOT NULL CHECK (btrim(unidade_medida) <> ''),

    CONSTRAINT fk_receita
        FOREIGN KEY (receita_id)
        REFERENCES receitas (id)
        ON DELETE CASCADE
);

CREATE INDEX idx_ingredientes_receita_id ON ingredientes (receita_id);

-- Chaves de API. Somente o hash SHA-256 (64 caracteres hexadecimais) é
-- armazenado; a restrição abaixo recusa uma chave gravada em texto puro.
CREATE TABLE api_keys (
    id        SERIAL PRIMARY KEY,
    nome      VARCHAR(100) NOT NULL CHECK (btrim(nome) <> ''),
    key_hash  CHAR(64)     NOT NULL UNIQUE CHECK (key_hash ~ '^[0-9a-f]{64}$'),
    ativa     BOOLEAN      NOT NULL DEFAULT TRUE,
    criada_em TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMIT;

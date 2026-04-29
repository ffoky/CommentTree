-- +goose Up

CREATE EXTENSION IF NOT EXISTS ltree;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE comments (
                          id         BIGSERIAL    PRIMARY KEY,
                          path       ltree        NOT NULL,
                          author     TEXT         NOT NULL CHECK (char_length(author) BETWEEN 1 AND 100),
                          content    TEXT         NOT NULL CHECK (char_length(content) BETWEEN 1 AND 10000),
                          created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
                          search_tsv tsvector     GENERATED ALWAYS AS (to_tsvector('russian', content)) STORED
);

CREATE INDEX comments_path_gist_idx  ON comments USING GIST  (path);
CREATE INDEX comments_path_btree_idx ON comments USING BTREE (path);
CREATE INDEX comments_search_gin_idx ON comments USING GIN   (search_tsv);
CREATE INDEX comments_created_at_idx ON comments (created_at DESC);

-- +goose Down

DROP TABLE IF EXISTS comments;
DROP EXTENSION IF EXISTS pg_trgm;
DROP EXTENSION IF EXISTS ltree;
-- +goose Up
CREATE TABLE urls (
    id BIGSERIAL PRIMARY KEY, 
    url TEXT NOT NULL, 
    short_code VARCHAR(20) NOT NULL UNIQUE, 
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    access_count INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS urls;
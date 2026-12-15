-- +goose Up
CREATE TABLE accounts (
    id   TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

-- +goose Down
DROP TABLE accounts;
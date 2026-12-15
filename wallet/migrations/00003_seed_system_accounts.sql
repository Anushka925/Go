-- +goose Up
INSERT INTO accounts (id, name) VALUES
    ('BANK', 'Outside money'),
    ('SHOP', 'Shops');

-- +goose Down
DELETE FROM accounts WHERE id IN ('BANK', 'SHOP');
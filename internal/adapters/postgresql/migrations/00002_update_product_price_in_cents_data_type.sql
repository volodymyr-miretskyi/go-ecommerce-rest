-- +goose Up
ALTER TABLE products 
ALTER COLUMN price_in_cents TYPE FLOAT;
ALTER TABLE products ADD CONSTRAINT price_check CHECK (price_in_cents >= 0);

-- +goose Down
ALTER TABLE products DROP CONSTRAINT IF EXISTS price_check;

-- 2. Знімаємо обмеження NOT NULL
ALTER TABLE products ALTER COLUMN price_in_cents TYPE INTEGER;
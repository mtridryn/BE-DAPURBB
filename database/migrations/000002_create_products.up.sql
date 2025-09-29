-- create products matching model.Product
CREATE TABLE products (
  id BIGSERIAL PRIMARY KEY,
  category_id SMALLINT,                -- maps to uint8 (0..255) safe as SMALLINT
  name VARCHAR(120) NOT NULL,
  description VARCHAR(255),
  code VARCHAR(40) UNIQUE,
  price NUMERIC(12,2) NOT NULL DEFAULT 0,
  stock_qty INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ
);
-- index on name if needed
CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);

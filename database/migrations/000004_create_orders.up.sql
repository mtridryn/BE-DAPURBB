-- create order_status type and orders + order_items
CREATE TYPE order_status AS ENUM ('pending','paid_pending_delivery','delivered','cancelled');

CREATE TABLE orders (
  id BIGSERIAL PRIMARY KEY,
  table_id INT REFERENCES restaurant_tables(id),
  guest_name TEXT,
  guest_phone TEXT,
  status order_status DEFAULT 'pending',
  total NUMERIC(12,2) DEFAULT 0,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE order_items (
  id BIGSERIAL PRIMARY KEY,
  order_id BIGINT REFERENCES orders(id) ON DELETE CASCADE,
  product_id BIGINT REFERENCES products(id),
  qty INT NOT NULL DEFAULT 1,
  price_each NUMERIC(12,2) NOT NULL
);

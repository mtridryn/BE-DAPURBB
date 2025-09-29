-- create tables (restaurant tables)
CREATE TABLE restaurant_tables (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  qr_code TEXT UNIQUE NOT NULL
);

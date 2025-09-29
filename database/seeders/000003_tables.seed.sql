INSERT INTO products (name, description, price, category_id, stock_qty)
VALUES
('Nasi Goreng Spesial','Nasi goreng khas',30000,
  (SELECT id::smallint FROM categories WHERE name='Makanan Utama'),
300),
('Chicken Wings','Goreng renyah',25000,
  (SELECT id::smallint FROM categories WHERE name='Appetizer'),
150),
('Americano','Kopi hitam',20000,
  (SELECT id::smallint FROM categories WHERE name='Minuman'),
200)
ON CONFLICT (code) DO NOTHING; -- if code present use conflict key, otherwise DO NOTHING by unique constraint not triggered; safe guard

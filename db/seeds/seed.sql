-- Demo data. Safe to run repeatedly (idempotent).
--   admin@orderflow.dev    / AdminPass123!
--   customer@orderflow.dev / CustomerPass123!
INSERT INTO users (email, password_hash, name, role) VALUES
  ('admin@orderflow.dev',    '$2a$10$FE6BfuWbawNNIb66xO0D8.cSoYFBm2qU6.QCVFiUSynakegW.K4uK', 'Demo Admin',    'admin'),
  ('customer@orderflow.dev', '$2a$10$wLPTshjYWoLtbY0u8z/XrukDasNTn3TYX7uPWFbFq136ROBBG/7vW',  'Demo Customer', 'customer')
ON CONFLICT (email) DO NOTHING;

INSERT INTO products (name, description, price, stock)
SELECT v.name, v.description, v.price, v.stock
FROM (VALUES
  ('Ceramic Mug',            'Hand-glazed 350 ml mug',               1800, 50),
  ('Stainless Water Bottle', 'Insulated, keeps drinks cold for 24h', 2500, 40),
  ('Canvas Tote Bag',        'Heavy-duty cotton tote',               1500, 100),
  ('Mechanical Keyboard',    'Hot-swappable, tactile switches',     12900, 15),
  ('Wireless Mouse',         'Ergonomic, 2.4 GHz',                   4500, 30),
  ('USB-C Hub',              '7-in-1 hub with HDMI',                 5900, 25),
  ('Desk Lamp',              'LED lamp, adjustable brightness',      3900, 20),
  ('Notebook A5',            'Dotted, 120 pages',                     900, 200),
  ('Gel Pen Set',            'Pack of 5 pens',                        700, 150),
  ('Laptop Stand',           'Foldable aluminium stand',             3400, 3)
) AS v(name, description, price, stock)
WHERE NOT EXISTS (SELECT 1 FROM products p WHERE p.name = v.name);

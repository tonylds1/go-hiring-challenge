CREATE TABLE IF NOT EXISTS product_categories (
    id   SERIAL PRIMARY KEY,
    code VARCHAR(32) UNIQUE NOT NULL,
    name VARCHAR(256) NOT NULL
);

INSERT INTO product_categories (code, name) VALUES
('clothing',     'Clothing'),
('shoes',        'Shoes'),
('accessories',  'Accessories');

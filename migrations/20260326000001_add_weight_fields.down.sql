-- Remove weight from products table
ALTER TABLE products DROP COLUMN IF EXISTS weight;

-- Remove total_weight from orders table
ALTER TABLE orders DROP COLUMN IF EXISTS total_weight;

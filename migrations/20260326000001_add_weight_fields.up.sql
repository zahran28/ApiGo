-- Add weight to products table
ALTER TABLE products ADD COLUMN weight INTEGER DEFAULT 200;

-- Add total_weight to orders table
ALTER TABLE orders ADD COLUMN total_weight INTEGER DEFAULT 0;

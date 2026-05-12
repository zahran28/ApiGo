-- Add size to order_items table
ALTER TABLE order_items ADD COLUMN size VARCHAR(50) DEFAULT '';

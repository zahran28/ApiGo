-- Remove size from order_items table
ALTER TABLE order_items DROP COLUMN IF EXISTS size;

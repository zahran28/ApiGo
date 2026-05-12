DROP TRIGGER IF EXISTS trg_products_search_update ON products;
DROP FUNCTION IF EXISTS products_search_vector_update();
DROP INDEX IF EXISTS idx_products_search_vector;
DROP INDEX IF EXISTS idx_products_rating;
ALTER TABLE products DROP COLUMN IF EXISTS search_vector;
ALTER TABLE products DROP COLUMN IF EXISTS average_rating;

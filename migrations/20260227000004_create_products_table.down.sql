DROP TRIGGER IF EXISTS trg_product_search_vector ON products;
DROP TRIGGER IF EXISTS trg_product_slug ON products;
DROP TRIGGER IF EXISTS trg_products_modtime ON products;

DROP INDEX IF EXISTS idx_products_search;
DROP INDEX IF EXISTS idx_products_attributes;
DROP INDEX IF EXISTS idx_products_active;
DROP INDEX IF EXISTS idx_products_category;

DROP TABLE IF EXISTS products;

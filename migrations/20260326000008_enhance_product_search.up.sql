-- Add tsvector column for full-text search performance
ALTER TABLE products ADD COLUMN IF NOT EXISTS search_vector tsvector;

-- Backfill existing rows
UPDATE products
SET search_vector = to_tsvector('english', name || ' ' || COALESCE(description, ''));

-- GIN index for fast full-text query
CREATE INDEX IF NOT EXISTS idx_products_search_vector ON products USING GIN(search_vector);

-- Auto-update trigger: keeps search_vector in sync on every insert/update
CREATE OR REPLACE FUNCTION products_search_vector_update() RETURNS trigger AS $$
BEGIN
    NEW.search_vector := to_tsvector('english', NEW.name || ' ' || COALESCE(NEW.description, ''));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_products_search_update ON products;
CREATE TRIGGER trg_products_search_update
    BEFORE INSERT OR UPDATE OF name, description ON products
    FOR EACH ROW EXECUTE FUNCTION products_search_vector_update();

-- Add average_rating column if needed by sort param
ALTER TABLE products ADD COLUMN IF NOT EXISTS average_rating NUMERIC(3,2) NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_products_rating ON products(average_rating);

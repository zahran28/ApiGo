-- Tabel Produk
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    sku VARCHAR(50) UNIQUE NOT NULL, -- Stock Keeping Unit (Kode Barang)
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(300) UNIQUE,
    description TEXT,
    price NUMERIC(12, 2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    attributes JSONB DEFAULT '{}'::jsonb, -- Spesifikasi Fleksibel (Warna, Ukuran, Tahun Mesin, dll)
    images JSONB DEFAULT '[]'::jsonb, -- Array Image URL & Alt Text buat SEO
    is_active BOOLEAN DEFAULT true,
    meta_title VARCHAR(150),
    meta_description TEXT,
    search_vector TSVECTOR, -- Kolom gaib buat Full-Text Search
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexing
CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_active ON products(is_active);
CREATE INDEX idx_products_attributes ON products USING GIN (attributes); 
CREATE INDEX idx_products_search ON products USING GIN (search_vector); 

-- Triggers
CREATE TRIGGER trg_products_modtime BEFORE UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_product_slug BEFORE INSERT OR UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION generate_slug_trigger();

CREATE TRIGGER trg_product_search_vector BEFORE INSERT OR UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION update_search_vector();

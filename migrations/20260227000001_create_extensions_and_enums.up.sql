-- 0. Aktifkan Ekstensi Bawaan Postgres
-- uuid-ossp buat bikin ID yang aman dan susah ditebak (bagus buat API)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- unaccent buat ngilangin tanda baca aneh di nama produk (misal: "Café" jadi "Cafe" buat slug)
CREATE EXTENSION IF NOT EXISTS "unaccent";

-- Buat Enum Role
CREATE TYPE user_role AS ENUM ('customer', 'admin', 'staff');

-- Buat Enum Auth Provider
CREATE TYPE auth_provider_type AS ENUM ('local', 'google', 'facebook');

-- Function untuk Auto Update Timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Function untuk Auto-Slug (SEO Magic)
CREATE OR REPLACE FUNCTION generate_slug_trigger()
RETURNS TRIGGER AS $$
BEGIN
    -- Hanya jalan kalau data baru atau nama barang diganti
    IF TG_OP = 'INSERT' OR NEW.name <> OLD.name THEN
        -- unaccent ngilangin huruf aneh, regex ganti spasi/simbol jadi strip '-'
        NEW.slug := lower(regexp_replace(unaccent(NEW.name), '[^a-zA-Z0-9]+', '-', 'g'));
        -- Hapus strip di awal/akhir biar bersih
        NEW.slug := trim(BOTH '-' FROM NEW.slug);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function untuk Smart Search Vector (FTS)
CREATE OR REPLACE FUNCTION update_search_vector()
RETURNS TRIGGER AS $$
BEGIN
    -- Menggabungkan Nama (Bobot A/Tertinggi), Deskripsi (Bobot B), dan JSON Attributes (Bobot C)
    NEW.search_vector :=
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.name, '')), 'A') ||
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.description, '')), 'B') ||
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.attributes::text, '')), 'C');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

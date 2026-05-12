-- 0. Drop Schema Lama (Idempotent: Aman Jika Dijalankan Berulang Kali)
DROP TABLE IF EXISTS newsletter_subscribers CASCADE;
DROP TABLE IF EXISTS push_subscriptions CASCADE;
DROP TABLE IF EXISTS order_evidences CASCADE;
DROP TABLE IF EXISTS order_notifications CASCADE;
DROP TABLE IF EXISTS refund_requests CASCADE;
DROP TABLE IF EXISTS store_settings CASCADE;
DROP TABLE IF EXISTS affiliate_payouts CASCADE;
DROP TABLE IF EXISTS affiliate_referrals CASCADE;
DROP TABLE IF EXISTS affiliates CASCADE;
DROP TABLE IF EXISTS chat_messages CASCADE;
DROP TABLE IF EXISTS broadcast_recipients CASCADE;
DROP TABLE IF EXISTS broadcast_templates CASCADE;
DROP TABLE IF EXISTS broadcast_campaigns CASCADE;
DROP TABLE IF EXISTS product_players CASCADE;
DROP TABLE IF EXISTS players CASCADE;
DROP TABLE IF EXISTS banners CASCADE;
DROP TABLE IF EXISTS reviews CASCADE;
DROP TABLE IF EXISTS voucher_usages CASCADE;
DROP TABLE IF EXISTS vouchers CASCADE;
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS wishlists CASCADE;
DROP TABLE IF EXISTS user_preferences CASCADE;
DROP TABLE IF EXISTS fx_rates CASCADE;
DROP TABLE IF EXISTS product_variants CASCADE;
DROP TABLE IF EXISTS order_status_histories CASCADE;
DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS tax_configs CASCADE;
DROP TABLE IF EXISTS addresses CASCADE;
DROP TABLE IF EXISTS user_sessions CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS categories CASCADE;

DROP TYPE IF EXISTS user_role CASCADE;
DROP TYPE IF EXISTS discount_type CASCADE;
DROP TYPE IF EXISTS notification_type CASCADE;
DROP TYPE IF EXISTS tax_config_apply_to CASCADE;
DROP TYPE IF EXISTS auth_provider_type CASCADE;
DROP TYPE IF EXISTS broadcast_type CASCADE;
DROP TYPE IF EXISTS target_audience CASCADE;
DROP TYPE IF EXISTS broadcast_status CASCADE;
DROP TYPE IF EXISTS recipient_status CASCADE;

DROP FUNCTION IF EXISTS update_updated_at_column CASCADE;
DROP FUNCTION IF EXISTS generate_slug_trigger CASCADE;
DROP FUNCTION IF EXISTS update_search_vector CASCADE;

-- 1. Aktifkan Ekstensi Bawaan Postgres
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "unaccent";

-- Buat Enum Role
CREATE TYPE user_role AS ENUM ('customer', 'admin', 'staff');

-- Buat Enum Auth Provider
CREATE TYPE auth_provider_type AS ENUM ('local', 'google', 'facebook');

-- ==========================================
-- 1. FUNCTIONS & TRIGGERS BASE
-- ==========================================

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
    IF TG_OP = 'INSERT' OR NEW.name <> OLD.name THEN
        NEW.slug := lower(regexp_replace(unaccent(NEW.name), '[^a-zA-Z0-9]+', '-', 'g'));
        NEW.slug := trim(BOTH '-' FROM NEW.slug);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function untuk Smart Search Vector (FTS)
CREATE OR REPLACE FUNCTION update_search_vector()
RETURNS TRIGGER AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.name, '')), 'A') ||
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.description, '')), 'B') ||
        setweight(to_tsvector('pg_catalog.simple', COALESCE(NEW.attributes::text, '')), 'C');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 2. TABEL USERS & SESSIONS
-- ==========================================
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255),
    role user_role NOT NULL DEFAULT 'customer',
    google_id VARCHAR(255) UNIQUE,
    facebook_id VARCHAR(255) UNIQUE,
    auth_provider auth_provider_type NOT NULL DEFAULT 'local',
    avatar_url TEXT,
    totp_secret TEXT,
    mfa_enabled BOOLEAN DEFAULT FALSE,
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    otp_code VARCHAR(10),
    otp_expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE,
    deactivation_reason TEXT,
    deactivated_by BIGINT REFERENCES users(id),
    permissions JSONB,
    last_active_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_last_active ON users(last_active_at);

CREATE TRIGGER trigger_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    refresh_token TEXT NOT NULL,
    user_agent TEXT,
    ip_address VARCHAR(45),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (name, email, password, role, is_active) 
VALUES ('Zahran Admin', 'admin@zaza.com', '$2a$10$3wRaKZqS1URVbeaCyW8L6OKvwSZzH8BeGVAghV.0peOI0oldbwZzq', 'admin', true);

-- ==========================================
-- 3. TABEL KATEGORI
-- ==========================================
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(150) UNIQUE,
    description TEXT,
    meta_title VARCHAR(150),
    meta_description TEXT,
    is_featured BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE TRIGGER trg_categories_modtime BEFORE UPDATE ON categories
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_category_slug BEFORE INSERT OR UPDATE ON categories
FOR EACH ROW EXECUTE FUNCTION generate_slug_trigger();

CREATE INDEX idx_categories_deleted_at ON categories(deleted_at);

-- ==========================================
-- 4. TABEL PRODUK
-- ==========================================
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    sku VARCHAR(50) UNIQUE NOT NULL, 
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(300) UNIQUE,
    description TEXT,
    price NUMERIC(12, 2) NOT NULL,
    original_price NUMERIC(12, 2) DEFAULT 0,
    discount_start_at TIMESTAMP WITH TIME ZONE,
    discount_end_at TIMESTAMP WITH TIME ZONE,
    stock INT NOT NULL DEFAULT 0,
    attributes JSONB DEFAULT '{}'::jsonb, 
    images JSONB DEFAULT '[]'::jsonb, 
    weight INT NOT NULL DEFAULT 200,
    is_active BOOLEAN DEFAULT true,
    meta_title VARCHAR(150),
    meta_description TEXT,
    badge VARCHAR(50) DEFAULT '',
    search_vector TSVECTOR, 
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_active ON products(is_active);
CREATE INDEX idx_products_attributes ON products USING GIN (attributes); 
CREATE INDEX idx_products_search ON products USING GIN (search_vector); 
CREATE INDEX idx_products_deleted_at ON products(deleted_at);
CREATE INDEX idx_products_stock ON products(stock);

CREATE TRIGGER trg_products_modtime BEFORE UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_product_slug BEFORE INSERT OR UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION generate_slug_trigger();

CREATE TRIGGER trg_product_search_vector BEFORE INSERT OR UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION update_search_vector();

-- ==========================================
-- 5. TABEL ADDRESSES
-- ==========================================
CREATE TABLE addresses (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    recipient VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    email VARCHAR(255) DEFAULT '',
    address_line1 TEXT NOT NULL,
    address_line2 TEXT,
    area_id VARCHAR(255) DEFAULT '',
    province_id VARCHAR(50),
    province VARCHAR(255),
    city_id VARCHAR(50),
    city VARCHAR(255),
    subdistrict_id VARCHAR(50),
    subdistrict VARCHAR(255),
    postal_code VARCHAR(20) NOT NULL,
    country VARCHAR(10) NOT NULL DEFAULT 'ID',
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    is_primary BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_addresses_user_id ON addresses(user_id);

-- ==========================================
-- 6. TABEL ORDERS & ITEMS
-- ==========================================
CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    address_id BIGINT REFERENCES addresses(id) ON DELETE SET NULL,
    order_number VARCHAR(255) UNIQUE NOT NULL,
    estimated_delivery_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    shipping_cost NUMERIC(15, 2) NOT NULL DEFAULT 0,
    shipping_service VARCHAR(100),
    courier_company VARCHAR(50) DEFAULT '',
    courier_type VARCHAR(50) DEFAULT '',
    total_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    total_tax_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    grand_total NUMERIC(15, 2) NOT NULL DEFAULT 0,
    voucher_code VARCHAR(50),
    midtrans_token VARCHAR(255),
    midtrans_url TEXT,
    midtrans_payment_type VARCHAR(50),
    payment_method VARCHAR(100),
    idempotency_key VARCHAR(255) UNIQUE,
    biteship_order_id VARCHAR(255) DEFAULT '',
    tracking_id VARCHAR(255) DEFAULT '',
    waybill_id VARCHAR(255) DEFAULT '',
    cart_session_id VARCHAR(255) DEFAULT '',
    tote_id VARCHAR(50),
    total_weight INT NOT NULL DEFAULT 0,
    affiliate_code VARCHAR(100),
    is_locked BOOLEAN DEFAULT FALSE,
    is_shipping_label_created BOOLEAN DEFAULT FALSE,
    shipping_label_url TEXT,
    picking_staff_id BIGINT REFERENCES users(id),
    verified_at TIMESTAMP WITH TIME ZONE,
    verified_by BIGINT REFERENCES users(id),
    packed_by BIGINT REFERENCES users(id),
    packed_at TIMESTAMP WITH TIME ZONE,
    label_printed_at TIMESTAMP WITH TIME ZONE,
    dispatched_by BIGINT REFERENCES users(id),
    dispatched_at TIMESTAMP WITH TIME ZONE,
    assigned_at TIMESTAMP WITH TIME ZONE,
    assignment_expires_at TIMESTAMP WITH TIME ZONE,
    picking_started_at TIMESTAMP WITH TIME ZONE,
    picking_started_by BIGINT REFERENCES users(id),
    packing_started_at TIMESTAMP WITH TIME ZONE,
    packing_started_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_number ON orders(order_number);
CREATE INDEX idx_orders_packed_by ON orders(packed_by);
CREATE INDEX idx_orders_dispatched_by ON orders(dispatched_by);
CREATE INDEX idx_orders_packed_at ON orders(packed_at);
CREATE INDEX idx_orders_created_at ON orders(created_at);
CREATE INDEX idx_orders_tote_id ON orders(tote_id);
CREATE INDEX idx_orders_affiliate_code ON orders(affiliate_code);
CREATE INDEX idx_orders_picking_staff ON orders(picking_staff_id);

CREATE TYPE tax_config_apply_to AS ENUM('all', 'category', 'product');

CREATE TABLE tax_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    rate DECIMAL(5,4) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    apply_to tax_config_apply_to NOT NULL DEFAULT 'all',
    category_ids JSONB DEFAULT '[]'::jsonb,
    product_ids JSONB DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_status_histories (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT REFERENCES orders(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL,
    action VARCHAR(50),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);
CREATE INDEX idx_order_status_histories_order_id ON order_status_histories(order_id);

CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID REFERENCES products(id) ON DELETE RESTRICT,
    product_name VARCHAR(255) NOT NULL,
    product_price NUMERIC(15, 2) NOT NULL,
    size VARCHAR(50) DEFAULT '',
    quantity INT NOT NULL DEFAULT 1,
    subtotal NUMERIC(15, 2) NOT NULL,
    tax_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    tax_snapshot JSONB DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- ==========================================
-- 7. TABEL LAINNYA (Banners, Reviews, Players)
-- ==========================================
CREATE TABLE reviews (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    product_id UUID REFERENCES products(id),
    order_id BIGINT REFERENCES orders(id),
    rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    admin_reply TEXT,
    replied_at TIMESTAMPTZ,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    UNIQUE(user_id, product_id, order_id)
);

CREATE INDEX IF NOT EXISTS idx_reviews_admin_reply ON reviews (admin_reply) WHERE admin_reply IS NULL;
CREATE INDEX IF NOT EXISTS idx_reviews_deleted_at ON reviews (deleted_at) WHERE deleted_at IS NULL;

CREATE TABLE banners (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    subtitle VARCHAR(255),
    image_url TEXT NOT NULL,
    link_url TEXT,
    position VARCHAR(50) NOT NULL DEFAULT 'hero',
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE players (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    position VARCHAR(100),
    squad_number INT,
    photo_url TEXT,
    slug VARCHAR(255) UNIQUE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE product_players (
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,
    player_id UUID REFERENCES players(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, player_id)
);

-- ==========================================
-- 8. ENTERPRISE FEATURES (Wishlist, Vouchers, Notifications, Variants, Locale)
-- ==========================================

-- A. Locale / Preferences
CREATE TABLE IF NOT EXISTS user_preferences (
    user_id     BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    currency    VARCHAR(3)  NOT NULL DEFAULT 'IDR',
    country     VARCHAR(10) NOT NULL DEFAULT 'ID',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fx_rates (
    from_currency VARCHAR(3) NOT NULL,
    to_currency   VARCHAR(3) NOT NULL,
    rate          NUMERIC(18,6) NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (from_currency, to_currency)
);

INSERT INTO fx_rates (from_currency, to_currency, rate) VALUES
    ('USD', 'IDR', 16300.000000),
    ('IDR', 'USD', 0.000061)
ON CONFLICT DO NOTHING;

-- B. Wishlist
CREATE TABLE IF NOT EXISTS wishlists (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id UUID   NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, product_id)
);
CREATE INDEX IF NOT EXISTS idx_wishlists_user_id ON wishlists(user_id);

-- C. Vouchers
CREATE TYPE discount_type AS ENUM ('percentage', 'fixed_amount');

CREATE TABLE IF NOT EXISTS vouchers (
    id               BIGSERIAL PRIMARY KEY,
    code             VARCHAR(50) UNIQUE NOT NULL,
    discount_type    discount_type NOT NULL,
    discount_value   NUMERIC(12,2) NOT NULL,
    min_order_value  NUMERIC(12,2) NOT NULL DEFAULT 0,
    max_discount_cap NUMERIC(12,2),
    valid_from       TIMESTAMPTZ NOT NULL,
    valid_until      TIMESTAMPTZ NOT NULL,
    usage_limit      INTEGER NOT NULL DEFAULT 1,
    usage_per_user   INTEGER NOT NULL DEFAULT 1,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS voucher_usages (
    id         BIGSERIAL PRIMARY KEY,
    voucher_id BIGINT NOT NULL REFERENCES vouchers(id),
    user_id    BIGINT NOT NULL REFERENCES users(id),
    order_id   BIGINT REFERENCES orders(id) ON DELETE SET NULL, -- BIGINT (matches orders.id)
    used_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_voucher_usages_voucher_id ON voucher_usages(voucher_id);
CREATE INDEX IF NOT EXISTS idx_voucher_usages_user_id ON voucher_usages(user_id);
CREATE INDEX IF NOT EXISTS idx_vouchers_code ON vouchers(code) WHERE is_active = TRUE;

-- D. Notifications
CREATE TYPE notification_type AS ENUM ('order_update','promo','review_reminder','system');

CREATE TABLE IF NOT EXISTS notifications (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       notification_type NOT NULL,
    title      VARCHAR(255) NOT NULL,
    message    TEXT NOT NULL,
    is_read    BOOLEAN NOT NULL DEFAULT FALSE,
    metadata   JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id     ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_user_unread ON notifications(user_id, is_read) WHERE is_read = FALSE;

-- E. Product Variants
CREATE TABLE IF NOT EXISTS product_variants (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id     UUID NOT NULL,
    size           VARCHAR(50),
    color          VARCHAR(50),
    sku            VARCHAR(100) UNIQUE,
    stock          INTEGER NOT NULL DEFAULT 0,
    price_modifier NUMERIC(12,2) NOT NULL DEFAULT 0,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_variants_product_id ON product_variants(product_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_sku ON product_variants(sku);

ALTER TABLE order_items ADD COLUMN IF NOT EXISTS variant_id UUID REFERENCES product_variants(id);
ALTER TABLE products ADD COLUMN IF NOT EXISTS average_rating NUMERIC(3,2) NOT NULL DEFAULT 0;

-- ==========================================
-- 9. CHAT MESSAGES (WebSocket Live Chat)
-- ==========================================
CREATE TABLE IF NOT EXISTS chat_messages (
    id          BIGSERIAL PRIMARY KEY,
    room_id     VARCHAR(100) NOT NULL,       -- e.g. "user_42"
    sender_id   BIGINT NOT NULL,             -- user ID
    sender_role VARCHAR(20) NOT NULL,        -- "customer" | "admin"
    msg_type    VARCHAR(20) NOT NULL DEFAULT 'message', -- "message" | "typing" | "read" | "system"
    content     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_room_id   ON chat_messages(room_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_sender_id ON chat_messages(sender_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_created_at ON chat_messages(created_at DESC);

-- ==========================================
-- 10. BROADCAST NOTIFICATIONS
-- ==========================================
CREATE TYPE broadcast_type AS ENUM ('discount', 'new_arrival', 'event', 'general');
CREATE TYPE target_audience AS ENUM ('all', 'segment');
CREATE TYPE broadcast_status AS ENUM ('draft', 'sending', 'sent', 'failed');
CREATE TYPE recipient_status AS ENUM ('pending', 'sent', 'failed');

CREATE TABLE broadcast_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    html_content TEXT NOT NULL,
    created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE broadcast_campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type broadcast_type NOT NULL DEFAULT 'general',
    target_audience target_audience NOT NULL DEFAULT 'all',
    segment_filter JSONB,
    status broadcast_status NOT NULL DEFAULT 'draft',
    total_target INT NOT NULL DEFAULT 0,
    total_sent INT NOT NULL DEFAULT 0,
    total_failed INT NOT NULL DEFAULT 0,
    sent_at TIMESTAMP,
    template_id UUID REFERENCES broadcast_templates(id) ON DELETE SET NULL,
    is_html BOOLEAN NOT NULL DEFAULT FALSE,
    created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE broadcast_recipients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES broadcast_campaigns(id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    email VARCHAR(255),
    status recipient_status NOT NULL DEFAULT 'pending',
    sent_at TIMESTAMP,
    error_message TEXT
);

CREATE INDEX idx_broadcast_recipients_campaign ON broadcast_recipients(campaign_id);
CREATE INDEX idx_broadcast_recipients_status ON broadcast_recipients(status);
CREATE INDEX idx_broadcast_recipients_email ON broadcast_recipients(email);

CREATE TABLE IF NOT EXISTS order_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_notifications_user_id ON order_notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_order_notifications_user_unread ON order_notifications(user_id, is_read) WHERE is_read = FALSE;

CREATE TRIGGER trg_broadcast_campaigns_modtime BEFORE UPDATE ON broadcast_campaigns
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Refund Requests
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'refund_reason_category') THEN
        CREATE TYPE refund_reason_category AS ENUM ('wrong_item', 'cancel_order', 'duplicate', 'other');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'refund_status') THEN
        CREATE TYPE refund_status AS ENUM ('pending', 'processing', 'approved', 'rejected', 'processed', 'gateway_error');
    END IF;
END $$;

-- Add missing enum values if type already exists
DO $$
BEGIN
    BEGIN ALTER TYPE refund_status ADD VALUE IF NOT EXISTS 'processing'; EXCEPTION WHEN duplicate_object THEN NULL; END;
    BEGIN ALTER TYPE refund_status ADD VALUE IF NOT EXISTS 'gateway_error'; EXCEPTION WHEN duplicate_object THEN NULL; END;
END $$;

CREATE TABLE IF NOT EXISTS refund_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id BIGINT UNIQUE NOT NULL REFERENCES orders(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT NOT NULL,
    reason_category refund_reason_category NOT NULL,
    status refund_status NOT NULL DEFAULT 'pending',
    refund_amount DECIMAL(15, 2) NOT NULL,
    admin_fee DECIMAL(15, 2) NOT NULL DEFAULT 0,
    net_refund_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    refund_method VARCHAR(50) NOT NULL,
    midtrans_refund_id VARCHAR(255),
    admin_note TEXT,
    processed_by BIGINT REFERENCES users(id),
    processed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Add columns if table already exists (idempotent)
ALTER TABLE refund_requests ADD COLUMN IF NOT EXISTS admin_fee DECIMAL(15, 2) NOT NULL DEFAULT 0;
ALTER TABLE refund_requests ADD COLUMN IF NOT EXISTS net_refund_amount DECIMAL(15, 2) NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_refund_requests_order_id ON refund_requests(order_id);
CREATE INDEX IF NOT EXISTS idx_refund_requests_user_id ON refund_requests(user_id);
CREATE INDEX IF NOT EXISTS idx_refund_requests_status ON refund_requests(status);

DROP TRIGGER IF EXISTS trg_refund_requests_modtime ON refund_requests;
CREATE TRIGGER trg_refund_requests_modtime BEFORE UPDATE ON refund_requests
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==========================================
-- 15. STORE SETTINGS
-- ==========================================
CREATE TABLE IF NOT EXISTS store_settings (
    id SERIAL PRIMARY KEY,
    key VARCHAR(100) UNIQUE NOT NULL,
    value TEXT NOT NULL,
    label VARCHAR(255),
    "group" VARCHAR(100),
    type VARCHAR(50) DEFAULT 'text',
    description TEXT,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Add columns if table already exists (idempotent)
ALTER TABLE store_settings ADD COLUMN IF NOT EXISTS label VARCHAR(255);
ALTER TABLE store_settings ADD COLUMN IF NOT EXISTS "group" VARCHAR(100);
ALTER TABLE store_settings ADD COLUMN IF NOT EXISTS type VARCHAR(50) DEFAULT 'text';

-- Fix trigger creation to be idempotent
DROP TRIGGER IF EXISTS trg_store_settings_modtime ON store_settings;
CREATE TRIGGER trg_store_settings_modtime BEFORE UPDATE ON store_settings
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert Default Store Settings
INSERT INTO store_settings (key, value, label, "group", type, description) VALUES
('store_name', 'ZAZA Store', 'Nama Toko', 'identity', 'text', 'Nama toko yang ditampilkan di website dan struk'),
('store_address', 'Gudang Zaza Utama, Jakarta', 'Alamat Toko', 'identity', 'textarea', 'Alamat fisik toko/gudang untuk pengiriman resi'),
('store_phone', '08123456789', 'Nomor Telepon', 'identity', 'text', 'Nomor telepon toko'),
('store_email', 'support@zazastore.com', 'Email CS', 'identity', 'text', 'Email customer service toko'),
('social_instagram', '@zazastore_id', 'Instagram', 'identity', 'text', 'Akun Instagram toko'),
('footer_note', 'Elite Retail Experience', 'Catatan Footer', 'identity', 'text', 'Teks kecil di bagian bawah website'),
('store_contact_name', 'Manager Zaza', 'Nama Kontak Pengirim (Biteship)', 'identity', 'text', 'Nama person yang akan muncul di label pengiriman sebagai pengirim'),
('store_contact_phone', '08123456789', 'No. Telepon Pengirim (Biteship)', 'identity', 'text', 'Nomor telepon pengirim untuk koordinasi kurir'),
('store_contact_email', 'warehouse@zaza.com', 'Email Warehouse', 'identity', 'text', 'Email warehouse untuk notifikasi Biteship'),
('store_postal_code', '12440', 'Kode Pos Gudang', 'identity', 'text', 'Kode pos asal pengiriman untuk hitung ongkir'),
('store_area_id', 'IDNP3CL10DT41', 'Biteship Area ID', 'identity', 'text', 'ID Area Biteship untuk lokasi akurat (IDNP...)'),
('store_latitude', '-6.200000', 'Latitude Gudang', 'identity', 'text', 'Koordinat Lintang untuk pickup point'),
('store_longitude', '106.816666', 'Longitude Gudang', 'identity', 'text', 'Koordinat Bujur untuk pickup point'),
('store_gmaps_iframe', '', 'Google Maps Embed URL', 'identity', 'textarea', 'URL src dari embed google maps (https://www.google.com/maps/embed?...)')

ON CONFLICT (key) DO UPDATE SET 
    label = EXCLUDED.label,
    "group" = EXCLUDED.group,
    type = EXCLUDED.type,
    description = EXCLUDED.description;



-- Logistic Workflow: Add new columns to orders table
ALTER TABLE orders ADD COLUMN IF NOT EXISTS is_locked BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS is_shipping_label_created BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS shipping_label_url TEXT DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS picking_staff_id BIGINT REFERENCES users(id);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS verified_at TIMESTAMPTZ;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS verified_by BIGINT;

-- Add is_picked to order_items for warehouse checklist
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS is_picked BOOLEAN NOT NULL DEFAULT false;

-- Add actor_id to order_status_histories for audit
ALTER TABLE order_status_histories ADD COLUMN IF NOT EXISTS actor_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_order_status_histories_actor ON order_status_histories(actor_id);

-- Create order_evidences table for photo proof uploads
CREATE TABLE IF NOT EXISTS order_evidences (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    stage VARCHAR(50) NOT NULL, -- gudang, packing, delivery
    image_url TEXT NOT NULL,
    upload_by BIGINT NOT NULL REFERENCES users(id),
    note TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_order_evidences_order_id ON order_evidences(order_id);
CREATE INDEX IF NOT EXISTS idx_order_evidences_stage ON order_evidences(stage);
CREATE INDEX IF NOT EXISTS idx_order_evidences_deleted_at ON order_evidences(deleted_at);

-- Index for picking staff assignment queries
CREATE INDEX IF NOT EXISTS idx_orders_picking_staff_id ON orders(picking_staff_id);
CREATE INDEX IF NOT EXISTS idx_orders_is_locked ON orders(is_locked);

-- Create newsletter_subscribers table
CREATE TABLE IF NOT EXISTS newsletter_subscribers (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    verification_token VARCHAR(100),
    is_verified BOOLEAN DEFAULT FALSE,
    subscribed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    verified_at TIMESTAMP,
    unsubscribed_at TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_newsletter_subscribers_email ON newsletter_subscribers(email);

-- Add trigger for updated_at
DROP TRIGGER IF EXISTS trigger_newsletter_subscribers_updated_at ON newsletter_subscribers;
CREATE TRIGGER trigger_newsletter_subscribers_updated_at
BEFORE UPDATE ON newsletter_subscribers
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Support Messages (Offline CS)
CREATE TABLE IF NOT EXISTS support_messages (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    phone TEXT NOT NULL,
    subject TEXT,
    message TEXT NOT NULL,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'PENDING',
    claimed_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    claimed_at TIMESTAMP WITH TIME ZONE,
    replied_via_email BOOLEAN NOT NULL DEFAULT FALSE,
    replied_via_wa BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_support_messages_deleted_at ON support_messages(deleted_at);
CREATE INDEX IF NOT EXISTS idx_support_messages_status ON support_messages(status);
CREATE INDEX IF NOT EXISTS idx_support_messages_user_id ON support_messages(user_id);

DROP TRIGGER IF EXISTS trigger_support_messages_updated_at ON support_messages;
CREATE TRIGGER trigger_support_messages_updated_at
BEFORE UPDATE ON support_messages
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Web Push Subscriptions
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    endpoint TEXT UNIQUE NOT NULL,
    p256dh TEXT NOT NULL,
    auth TEXT NOT NULL,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_push_subs_user_id ON push_subscriptions(user_id);

DROP TRIGGER IF EXISTS trigger_push_subs_updated_at ON push_subscriptions;
CREATE TRIGGER trigger_push_subs_updated_at
BEFORE UPDATE ON push_subscriptions
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- ==========================================
-- 17. AFFILIATE SYSTEM
-- ==========================================
CREATE TABLE IF NOT EXISTS affiliates (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    code VARCHAR(50) NOT NULL UNIQUE,
    commission_rate DECIMAL(5,2) NOT NULL DEFAULT 5.00,
    tier VARCHAR(20) NOT NULL DEFAULT 'BRONZE', -- BRONZE, SILVER, GOLD
    balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    total_earned DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    total_completed_referrals BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, INACTIVE, SUSPENDED
    is_active BOOLEAN NOT NULL DEFAULT true,
    -- Default payout preferences (saved so partner doesn't re-enter each time)
    default_payout_method VARCHAR(20) DEFAULT 'BANK',
    default_bank_name VARCHAR(100),
    default_bank_account_number VARCHAR(50),
    default_bank_account_name VARCHAR(100),
    default_ewallet_provider VARCHAR(50),
    default_ewallet_number VARCHAR(50),
    -- Compliance
    terms_accepted_at TIMESTAMPTZ,
    suspended_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS affiliate_referrals (
    id BIGSERIAL PRIMARY KEY,
    affiliate_id BIGINT NOT NULL REFERENCES affiliates(id) ON DELETE CASCADE,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    commission_amount DECIMAL(15,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, COMPLETED, CANCELLED
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS affiliate_payouts (
    id BIGSERIAL PRIMARY KEY,
    affiliate_id BIGINT NOT NULL REFERENCES affiliates(id) ON DELETE CASCADE,
    amount DECIMAL(15,2) NOT NULL,
    method VARCHAR(20) NOT NULL DEFAULT 'BANK', -- BANK, EWALLET, STORE_CREDIT
    -- Bank transfer fields
    bank_name VARCHAR(100),
    bank_account_number VARCHAR(50),
    bank_account_name VARCHAR(100),
    -- E-Wallet fields
    ewallet_provider VARCHAR(50),
    ewallet_number VARCHAR(50),
    -- Status & tracking
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, APPROVED, REJECTED, PAID
    admin_notes TEXT,
    reference_number VARCHAR(100), -- Transfer reference from admin
    is_store_credit BOOLEAN NOT NULL DEFAULT false,
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add affiliate_code to orders table (idempotent)
ALTER TABLE orders ADD COLUMN IF NOT EXISTS affiliate_code VARCHAR(50);
CREATE INDEX IF NOT EXISTS idx_orders_affiliate_code ON orders(affiliate_code);
CREATE INDEX IF NOT EXISTS idx_affiliates_code ON affiliates(code);
CREATE INDEX IF NOT EXISTS idx_affiliate_referrals_affiliate_id ON affiliate_referrals(affiliate_id);
CREATE INDEX IF NOT EXISTS idx_affiliate_payouts_affiliate_id ON affiliate_payouts(affiliate_id);
CREATE INDEX IF NOT EXISTS idx_affiliate_payouts_status ON affiliate_payouts(status);

DROP TRIGGER IF EXISTS trigger_affiliates_updated_at ON affiliates;
CREATE TRIGGER trigger_affiliates_updated_at
BEFORE UPDATE ON affiliates
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS trigger_affiliate_referrals_updated_at ON affiliate_referrals;
CREATE TRIGGER trigger_affiliate_referrals_updated_at
BEFORE UPDATE ON affiliate_referrals
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS trigger_affiliate_payouts_updated_at ON affiliate_payouts;
CREATE TRIGGER trigger_affiliate_payouts_updated_at
BEFORE UPDATE ON affiliate_payouts
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

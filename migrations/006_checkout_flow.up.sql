-- Migration: Add checkout flow columns
-- Address: area_id, country, email
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS area_id VARCHAR(255) DEFAULT '';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS country VARCHAR(10) NOT NULL DEFAULT 'ID';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS email VARCHAR(255) DEFAULT '';

-- Order: courier details + logistics tracking + idempotency
ALTER TABLE orders ADD COLUMN IF NOT EXISTS courier_company VARCHAR(50) DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS courier_type VARCHAR(50) DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255) UNIQUE;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS biteship_order_id VARCHAR(255) DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS tracking_id VARCHAR(255) DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS waybill_id VARCHAR(255) DEFAULT '';

-- Migration: Add Order Fulfillment Audit Fields
-- Standardizing the fulfillment workflow with accountability tracking.

ALTER TABLE orders 
ADD COLUMN IF NOT EXISTS packed_by BIGINT REFERENCES users(id),
ADD COLUMN IF NOT EXISTS packed_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS label_printed_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS dispatched_by BIGINT REFERENCES users(id),
ADD COLUMN IF NOT EXISTS dispatched_at TIMESTAMP WITH TIME ZONE;

-- Indexing for reporting and performance
CREATE INDEX IF NOT EXISTS idx_orders_packed_by ON orders(packed_by);
CREATE INDEX IF NOT EXISTS idx_orders_dispatched_by ON orders(dispatched_by);
CREATE INDEX IF NOT EXISTS idx_orders_packed_at ON orders(packed_at);

-- Migration: Add index to order_number (MED-19)
-- Purpose: Speed up webhook lookups and tracking searches.

-- UP
CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_order_number ON orders(order_number);

-- DOWN
DROP INDEX IF EXISTS idx_orders_order_number;

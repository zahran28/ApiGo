DROP INDEX IF EXISTS idx_orders_cart_session_id;
ALTER TABLE orders DROP COLUMN IF EXISTS cart_session_id;

DROP TABLE IF EXISTS "order_status_histories";
ALTER TABLE "orders" DROP COLUMN IF EXISTS "estimated_delivery_at";
ALTER TABLE "orders" DROP COLUMN IF EXISTS "order_number";

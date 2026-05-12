ALTER TABLE "orders" ADD COLUMN "order_number" VARCHAR(255) UNIQUE;
ALTER TABLE "orders" ADD COLUMN "estimated_delivery_at" TIMESTAMP WITH TIME ZONE;

-- Backfill order_number for existing rows
UPDATE "orders" SET "order_number" = 'ZAZA-LEGACY-' || id WHERE "order_number" IS NULL;

-- Now make it NOT NULL
ALTER TABLE "orders" ALTER COLUMN "order_number" SET NOT NULL;

CREATE TABLE "order_status_histories" (
    "id" BIGSERIAL PRIMARY KEY,
    "order_id" BIGINT NOT NULL REFERENCES "orders"("id") ON DELETE CASCADE,
    "status" VARCHAR(50) NOT NULL,
    "description" TEXT,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX "idx_order_status_histories_order_id" ON "order_status_histories"("order_id");

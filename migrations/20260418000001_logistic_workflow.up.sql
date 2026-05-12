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

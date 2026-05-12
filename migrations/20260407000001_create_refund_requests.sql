-- Create refund_requests table
CREATE TYPE refund_reason_category AS ENUM ('wrong_item', 'cancel_order', 'duplicate', 'other');
CREATE TYPE refund_status AS ENUM ('pending', 'approved', 'rejected', 'processed');

CREATE TABLE refund_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id BIGINT UNIQUE NOT NULL REFERENCES orders(id), -- 1 order max 1 refund
    user_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT NOT NULL,
    reason_category refund_reason_category NOT NULL,
    status refund_status NOT NULL DEFAULT 'pending',
    refund_amount DECIMAL(15, 2) NOT NULL,
    refund_method VARCHAR(50) NOT NULL,
    midtrans_refund_id VARCHAR(255),
    admin_note TEXT,
    processed_by BIGINT REFERENCES users(id),
    processed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refund_requests_order_id ON refund_requests(order_id);
CREATE INDEX idx_refund_requests_user_id ON refund_requests(user_id);
CREATE INDEX idx_refund_requests_status ON refund_requests(status);

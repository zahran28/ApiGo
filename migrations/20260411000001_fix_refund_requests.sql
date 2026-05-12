-- Fix refund_requests table: add missing columns and enum value

-- Add 'processing' to refund_status enum
ALTER TYPE refund_status ADD VALUE IF NOT EXISTS 'processing';
-- Add 'gateway_error' to refund_status enum
ALTER TYPE refund_status ADD VALUE IF NOT EXISTS 'gateway_error';

-- Add missing columns
ALTER TABLE refund_requests ADD COLUMN IF NOT EXISTS admin_fee DECIMAL(15, 2) NOT NULL DEFAULT 0;
ALTER TABLE refund_requests ADD COLUMN IF NOT EXISTS net_refund_amount DECIMAL(15, 2) NOT NULL DEFAULT 0;

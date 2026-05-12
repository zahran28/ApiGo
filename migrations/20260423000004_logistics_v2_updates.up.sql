-- Migration: Logistics V2 Updates
-- Purpose: Support Smart Auto-Assignment, Tote Mapping, and Performance Tracking

-- 1. Update Users Table for Heartbeat/Presence Tracking
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_active_at TIMESTAMP WITH TIME ZONE;

-- 2. Update Orders Table for Logistics Optimization
ALTER TABLE orders ADD COLUMN IF NOT EXISTS tote_id VARCHAR(50);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS assignment_expires_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS picking_started_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS packing_started_at TIMESTAMP WITH TIME ZONE;

-- 3. Add Indexes for Performance Tracking and Quick Lookups
CREATE INDEX IF NOT EXISTS idx_orders_tote_id ON orders(tote_id);
CREATE INDEX IF NOT EXISTS idx_orders_status_picking_staff ON orders(status, picking_staff_id) WHERE status = 'PICKING';
CREATE INDEX IF NOT EXISTS idx_users_last_active ON users(last_active_at);

-- 4. Add Constraints or Default values if necessary in current session (Optional)
-- Note: existing columns packed_by and packed_at are already present in based on schema.sql

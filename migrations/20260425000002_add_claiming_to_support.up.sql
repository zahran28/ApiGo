-- Migration: Add Claiming Columns to Support Messages
ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS claimed_by BIGINT REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMP WITH TIME ZONE;

-- Add index for better performance on filtering claimed messages
CREATE INDEX IF NOT EXISTS idx_support_messages_claimed_by ON support_messages(claimed_by);

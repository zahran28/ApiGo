-- Allow NULL user_id for guest/newsletter subscribers
ALTER TABLE broadcast_recipients ALTER COLUMN user_id DROP NOT NULL;

-- Remove foreign key constraint if it exists and depends on NOT NULL (usually not, but good to check)
-- Standard REFERENCES doesn't require NOT NULL.

-- Add email column to track where it was sent for guests
ALTER TABLE broadcast_recipients ADD COLUMN email VARCHAR(255);

-- Index for email
CREATE INDEX idx_broadcast_recipients_email ON broadcast_recipients(email);

-- Migration: Add Reply Tracking Flags to Support Messages
ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_email BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_wa BOOLEAN NOT NULL DEFAULT FALSE;

-- 20260327000001_optimize_chat_indexes.up.sql
-- Optimasi performa untuk riwayat chat jangka panjang (1 thn+)

-- Index untuk mempercepat query GetHistory (WHERE room_id = ? ORDER BY created_at DESC)
CREATE INDEX IF NOT EXISTS idx_chat_messages_room_created ON chat_messages (room_id, created_at DESC);

-- Index untuk mempercepat query GetActiveRooms (SELECT DISTINCT ON (room_id)... WHERE sender_role = 'customer')
CREATE INDEX IF NOT EXISTS idx_chat_messages_admin_rooms ON chat_messages (sender_role, room_id, created_at DESC);

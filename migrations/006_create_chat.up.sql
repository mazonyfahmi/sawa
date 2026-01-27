-- Migration: 006_create_chat
-- Description: Create chat threads and messages tables

CREATE TABLE IF NOT EXISTS chat_threads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id UUID REFERENCES orders(id) ON DELETE SET NULL,  -- Optional: link to order
    subject VARCHAR(255),
    is_closed BOOLEAN DEFAULT FALSE,
    last_message_at TIMESTAMPTZ,
    last_admin_read_at TIMESTAMPTZ,
    last_user_read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for user's threads
CREATE INDEX IF NOT EXISTS idx_chat_threads_user_id ON chat_threads(user_id);

-- Index for order-related threads
CREATE INDEX IF NOT EXISTS idx_chat_threads_order_id ON chat_threads(order_id);

-- Index for unread messages (admin view)
CREATE INDEX IF NOT EXISTS idx_chat_threads_unread ON chat_threads(last_message_at)
    WHERE is_closed = FALSE;

CREATE TRIGGER update_chat_threads_updated_at
    BEFORE UPDATE ON chat_threads
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Chat Messages
-- ============================================
CREATE TABLE IF NOT EXISTS chat_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id UUID NOT NULL REFERENCES chat_threads(id) ON DELETE CASCADE,
    sender_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    content TEXT NOT NULL,
    is_from_admin BOOLEAN NOT NULL DEFAULT FALSE,
    attachment_key VARCHAR(500),  -- Optional file attachment
    attachment_name VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for thread messages (pagination)
CREATE INDEX IF NOT EXISTS idx_chat_messages_thread_id ON chat_messages(thread_id, created_at DESC);

-- Update thread's last_message_at on new message
CREATE OR REPLACE FUNCTION update_thread_last_message()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE chat_threads 
    SET last_message_at = NEW.created_at,
        updated_at = NOW()
    WHERE id = NEW.thread_id;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER chat_messages_update_thread
    AFTER INSERT ON chat_messages
    FOR EACH ROW
    EXECUTE FUNCTION update_thread_last_message();

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- DROP TRIGGER IF EXISTS chat_messages_update_thread ON chat_messages;
-- DROP FUNCTION IF EXISTS update_thread_last_message();
-- DROP TABLE IF EXISTS chat_messages;
-- DROP TABLE IF EXISTS chat_threads;

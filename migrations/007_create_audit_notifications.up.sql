-- Migration: 007_create_audit_notifications
-- Description: Create audit logs and notification outbox tables

-- ============================================
-- Audit Logs
-- ============================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    request_id UUID,  -- Correlation with request
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for user activity
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id, created_at DESC);

-- Index for entity history
CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id, created_at DESC);

-- Index for action filtering
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action, created_at DESC);

-- Index for time-based queries
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC);

-- ============================================
-- Notification Outbox (for reliable email delivery)
-- ============================================
CREATE TYPE notification_status AS ENUM ('PENDING', 'PROCESSING', 'SENT', 'FAILED');
CREATE TYPE notification_type AS ENUM (
    'ORDER_SUBMITTED',
    'PAYMENT_REQUIRED',
    'PAYMENT_APPROVED',
    'PAYMENT_REJECTED',
    'ORDER_STATUS_CHANGED',
    'ORDER_EXPIRED',
    'CHAT_MESSAGE',
    'WELCOME'
);

CREATE TABLE IF NOT EXISTS notification_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type notification_type NOT NULL,
    recipient_email VARCHAR(255) NOT NULL,
    subject VARCHAR(500) NOT NULL,
    body TEXT NOT NULL,
    metadata JSONB DEFAULT '{}'::jsonb,  -- Additional data for template
    status notification_status NOT NULL DEFAULT 'PENDING',
    attempts INTEGER DEFAULT 0,
    max_attempts INTEGER DEFAULT 3,
    last_attempt_at TIMESTAMPTZ,
    last_error TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for pending notifications (worker queue)
CREATE INDEX IF NOT EXISTS idx_notification_outbox_pending ON notification_outbox(created_at)
    WHERE status = 'PENDING' AND attempts < max_attempts;

-- Index for user notifications
CREATE INDEX IF NOT EXISTS idx_notification_outbox_user_id ON notification_outbox(user_id, created_at DESC);

-- ============================================
-- Refresh Tokens (for JWT auth)
-- ============================================
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,  -- SHA256 of token
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ
);

-- Index for token lookup
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_hash ON refresh_tokens(token_hash);

-- Index for cleanup of expired tokens
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens(expires_at)
    WHERE revoked_at IS NULL;

-- Index for user's tokens
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- DROP TABLE IF EXISTS refresh_tokens;
-- DROP TABLE IF EXISTS notification_outbox;
-- DROP TYPE IF EXISTS notification_type;
-- DROP TYPE IF EXISTS notification_status;
-- DROP TABLE IF EXISTS audit_logs;

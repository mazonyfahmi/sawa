-- Migration: 004_create_payments
-- Description: Create payment receipts and wallet ledger tables

-- Receipt status enum
CREATE TYPE receipt_status AS ENUM ('PENDING', 'APPROVED', 'REJECTED', 'VOID');

CREATE TABLE IF NOT EXISTS payment_receipts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    amount_piastres BIGINT NOT NULL,
    file_key VARCHAR(500) NOT NULL,
    file_name VARCHAR(255),
    file_size INTEGER,
    content_type VARCHAR(100),
    file_hash VARCHAR(64) NOT NULL,  -- SHA256
    status receipt_status NOT NULL DEFAULT 'PENDING',
    reviewed_by UUID REFERENCES users(id),
    rejection_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMPTZ,
    
    CONSTRAINT receipts_amount_positive CHECK (amount_piastres > 0)
);

-- Index for order receipts
CREATE INDEX IF NOT EXISTS idx_payment_receipts_order_id ON payment_receipts(order_id);

-- Index for pending receipts (admin review queue)
CREATE INDEX IF NOT EXISTS idx_payment_receipts_pending ON payment_receipts(status, created_at)
    WHERE status = 'PENDING';

-- Index for idempotency lookups
CREATE INDEX IF NOT EXISTS idx_payment_receipts_idempotency ON payment_receipts(idempotency_key);

-- ============================================
-- Wallet Transactions (Ledger)
-- Balance is ALWAYS derived from SUM of transactions
-- ============================================
CREATE TYPE wallet_transaction_type AS ENUM (
    'CREDIT_RECEIPT',    -- Credit from approved bank transfer
    'CREDIT_REFUND',     -- Credit from order refund
    'DEBIT_ORDER',       -- Debit for order payment
    'ADJUSTMENT'         -- Admin adjustment
);

CREATE TABLE IF NOT EXISTS wallet_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    amount_piastres BIGINT NOT NULL,  -- Positive for credit, negative for debit
    type wallet_transaction_type NOT NULL,
    reference_type VARCHAR(50),  -- 'order', 'receipt', etc.
    reference_id UUID,           -- ID of related entity
    description TEXT,
    created_by UUID REFERENCES users(id),  -- Admin who created adjustment
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for user wallet history
CREATE INDEX IF NOT EXISTS idx_wallet_transactions_user_id ON wallet_transactions(user_id, created_at DESC);

-- Index for reference lookups (e.g., find transaction for a specific order)
CREATE INDEX IF NOT EXISTS idx_wallet_transactions_reference ON wallet_transactions(reference_type, reference_id);

-- ============================================
-- Helper view for wallet balance (optional, for convenience)
-- ============================================
CREATE OR REPLACE VIEW wallet_balances AS
SELECT 
    user_id,
    COALESCE(SUM(amount_piastres), 0) as balance_piastres,
    COUNT(*) as transaction_count,
    MAX(created_at) as last_transaction_at
FROM wallet_transactions
GROUP BY user_id;

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- DROP VIEW IF EXISTS wallet_balances;
-- DROP TABLE IF EXISTS wallet_transactions;
-- DROP TYPE IF EXISTS wallet_transaction_type;
-- DROP TABLE IF EXISTS payment_receipts;
-- DROP TYPE IF EXISTS receipt_status;

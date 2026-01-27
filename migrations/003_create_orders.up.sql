-- Migration: 003_create_orders
-- Description: Create orders and related tables

-- Order status enum type for validation
CREATE TYPE order_status AS ENUM (
    'DRAFT',
    'SUBMITTED',
    'PAYMENT_REQUIRED',
    'PAYMENT_UNDER_REVIEW',
    'PAYMENT_REJECTED',
    'PAYMENT_CONFIRMED',
    'SENT_TO_AGENT',
    'IN_PROCESS',
    'APPROVED',
    'VISA_ISSUED',
    'DELIVERED',
    'CANCELLED',
    'EXPIRED'
);

CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    service_id UUID NOT NULL REFERENCES services(id) ON DELETE RESTRICT,
    status order_status NOT NULL DEFAULT 'DRAFT',
    total_amount_piastres BIGINT NOT NULL,
    wallet_amount_piastres BIGINT DEFAULT 0,  -- Amount paid from wallet
    bank_amount_piastres BIGINT DEFAULT 0,    -- Amount paid via bank transfer
    payment_deadline TIMESTAMPTZ,
    notes TEXT,
    admin_notes TEXT,  -- Internal admin notes
    template_version_id UUID,  -- Reference to tracking template version
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT orders_amount_positive CHECK (total_amount_piastres >= 0),
    CONSTRAINT orders_wallet_positive CHECK (wallet_amount_piastres >= 0),
    CONSTRAINT orders_bank_positive CHECK (bank_amount_piastres >= 0)
);

-- Index for user's orders
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);

-- Index for service orders
CREATE INDEX IF NOT EXISTS idx_orders_service_id ON orders(service_id);

-- Index for status filtering
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

-- Index for expiration job (find orders past deadline)
CREATE INDEX IF NOT EXISTS idx_orders_payment_deadline ON orders(payment_deadline) 
    WHERE status = 'PAYMENT_REQUIRED';

-- Composite index for admin listing with sorting
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);

CREATE TRIGGER update_orders_updated_at
    BEFORE UPDATE ON orders
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Order Travelers (1..M per order)
-- ============================================
CREATE TYPE gender_type AS ENUM ('MALE', 'FEMALE');

CREATE TABLE IF NOT EXISTS order_travelers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    full_name VARCHAR(255) NOT NULL,
    nationality VARCHAR(100) NOT NULL,
    passport_no VARCHAR(50) NOT NULL,
    passport_expiry DATE NOT NULL,
    date_of_birth DATE NOT NULL,
    gender gender_type NOT NULL,
    notes TEXT,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_travelers_order_id ON order_travelers(order_id);

CREATE TRIGGER update_order_travelers_updated_at
    BEFORE UPDATE ON order_travelers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Order Documents (passport images, etc)
-- ============================================
CREATE TYPE document_category AS ENUM (
    'PASSPORT',
    'PHOTO',
    'VISA_FORM',
    'SUPPORTING',
    'OTHER'
);

CREATE TABLE IF NOT EXISTS order_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    traveler_id UUID REFERENCES order_travelers(id) ON DELETE SET NULL,
    category document_category NOT NULL,
    file_key VARCHAR(500) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size INTEGER NOT NULL,
    content_type VARCHAR(100) NOT NULL,
    file_hash VARCHAR(64) NOT NULL,  -- SHA256
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_documents_order_id ON order_documents(order_id);
CREATE INDEX IF NOT EXISTS idx_order_documents_traveler_id ON order_documents(traveler_id);

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- DROP TABLE IF EXISTS order_documents;
-- DROP TYPE IF EXISTS document_category;
-- DROP TABLE IF EXISTS order_travelers;
-- DROP TYPE IF EXISTS gender_type;
-- DROP TABLE IF EXISTS orders;
-- DROP TYPE IF EXISTS order_status;

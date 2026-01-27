-- Migration: 002_create_services
-- Description: Create services table for visa/umrah packages

CREATE TABLE IF NOT EXISTS services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    country VARCHAR(100),
    visa_type VARCHAR(100),
    price_piastres BIGINT NOT NULL,  -- SDG in smallest unit (1 SDG = 100 piastres)
    description TEXT,
    requirements JSONB DEFAULT '[]'::jsonb,
    active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT services_price_positive CHECK (price_piastres >= 0)
);

-- Index for active services listing
CREATE INDEX IF NOT EXISTS idx_services_active ON services(active) WHERE active = TRUE;

-- Index for filtering by country
CREATE INDEX IF NOT EXISTS idx_services_country ON services(country);

-- Index for filtering by visa type
CREATE INDEX IF NOT EXISTS idx_services_visa_type ON services(visa_type);

CREATE TRIGGER update_services_updated_at
    BEFORE UPDATE ON services
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Service Images (Gallery)
-- ============================================
CREATE TABLE IF NOT EXISTS service_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    file_key VARCHAR(500) NOT NULL,
    file_name VARCHAR(255),
    file_size INTEGER,
    content_type VARCHAR(100),
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_service_images_service_id ON service_images(service_id);

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- DROP TABLE IF EXISTS service_images;
-- DROP TABLE IF EXISTS services;

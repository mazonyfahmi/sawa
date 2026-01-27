-- Migration: 005_create_tracking
-- Description: Create tracking templates and order step statuses

-- ============================================
-- Tracking Flow Templates (versioned)
-- ============================================
CREATE TABLE IF NOT EXISTS tracking_flow_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN DEFAULT TRUE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT tracking_templates_version_positive CHECK (version > 0),
    CONSTRAINT tracking_templates_unique_version UNIQUE (name, version)
);

CREATE INDEX IF NOT EXISTS idx_tracking_templates_active ON tracking_flow_templates(is_active)
    WHERE is_active = TRUE;

CREATE TRIGGER update_tracking_templates_updated_at
    BEFORE UPDATE ON tracking_flow_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Template Steps (steps within a template)
-- ============================================
CREATE TABLE IF NOT EXISTS tracking_template_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES tracking_flow_templates(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_optional BOOLEAN DEFAULT FALSE,
    expected_duration_hours INTEGER,  -- Expected time to complete step
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_template_steps_template_id ON tracking_template_steps(template_id);

-- ============================================
-- Order Step Statuses (timeline for each order)
-- ============================================
CREATE TYPE step_status AS ENUM ('PENDING', 'IN_PROGRESS', 'COMPLETED', 'SKIPPED');

CREATE TABLE IF NOT EXISTS order_step_statuses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    template_step_id UUID NOT NULL REFERENCES tracking_template_steps(id) ON DELETE RESTRICT,
    template_version_id UUID NOT NULL REFERENCES tracking_flow_templates(id) ON DELETE RESTRICT,
    status step_status NOT NULL DEFAULT 'PENDING',
    notes TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    completed_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT order_steps_unique UNIQUE (order_id, template_step_id)
);

CREATE INDEX IF NOT EXISTS idx_order_step_statuses_order_id ON order_step_statuses(order_id);

CREATE TRIGGER update_order_step_statuses_updated_at
    BEFORE UPDATE ON order_step_statuses
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Add foreign key from orders to templates
-- ============================================
ALTER TABLE orders 
    ADD CONSTRAINT fk_orders_template_version 
    FOREIGN KEY (template_version_id) 
    REFERENCES tracking_flow_templates(id) ON DELETE SET NULL;

-- ============================================
-- DOWN MIGRATION
-- ============================================
-- ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_template_version;
-- DROP TABLE IF EXISTS order_step_statuses;
-- DROP TYPE IF EXISTS step_status;
-- DROP TABLE IF EXISTS tracking_template_steps;
-- DROP TABLE IF EXISTS tracking_flow_templates;

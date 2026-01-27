-- Seed data for development

-- Insert test admin user (password: admin123)
INSERT INTO users (id, email, password_hash, name, phone, role, email_verified, email_verified_at, created_at, updated_at)
VALUES (
    'a0000000-0000-0000-0000-000000000001',
    'admin@sawaa.com',
    '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq8KvXZ6S7hb8CzLRGZZhR9KYfQhqe', -- admin123
    'System Administrator',
    '+249123456789',
    'admin',
    true,
    NOW(),
    NOW(),
    NOW()
);

-- Insert test regular user (password: user123)
INSERT INTO users (id, email, password_hash, name, phone, role, email_verified, email_verified_at, created_at, updated_at)
VALUES (
    'a0000000-0000-0000-0000-000000000002',
    'user@example.com',
    '$2a$10$NxLDWe5DXQVQ6xYL8oZPY.3ZQYN9xLQO3q7cXcBZoVB3q3q3Q3Q3Q', -- user123
    'Test User',
    '+249987654321',
    'user',
    true,
    NOW(),
    NOW(),
    NOW()
);

-- Insert sample visa services
INSERT INTO services (id, title, country, visa_type, price_piastres, description, requirements, active, created_at, updated_at)
VALUES
    (
        'b0000000-0000-0000-0000-000000000001',
        'Saudi Arabia Tourist Visa',
        'Saudi Arabia',
        'tourist',
        150000, -- 1500 SDG in piastres
        'Experience the rich heritage and modern wonders of Saudi Arabia with our hassle-free tourist visa service.',
        '["Valid passport (6 months validity)", "2 passport photos", "Bank statement", "Travel itinerary", "Hotel booking"]',
        true,
        NOW(),
        NOW()
    ),
    (
        'b0000000-0000-0000-0000-000000000002',
        'UAE Visit Visa (30 Days)',
        'UAE',
        'visit',
        200000, -- 2000 SDG in piastres
        'Visit the stunning UAE for business or leisure with our quick processing visa service.',
        '["Valid passport (6 months validity)", "2 passport photos", "Proof of accommodation", "Return flight tickets"]',
        true,
        NOW(),
        NOW()
    ),
    (
        'b0000000-0000-0000-0000-000000000003',
        'Egypt Tourist Visa',
        'Egypt',
        'tourist',
        100000, -- 1000 SDG in piastres
        'Explore the ancient pyramids and vibrant culture of Egypt.',
        '["Valid passport (6 months validity)", "1 passport photo", "Hotel reservation"]',
        true,
        NOW(),
        NOW()
    ),
    (
        'b0000000-0000-0000-0000-000000000004',
        'Turkey e-Visa',
        'Turkey',
        'tourist',
        75000, -- 750 SDG in piastres
        'Quick electronic visa for Turkey - processing within 24 hours.',
        '["Valid passport (6 months validity)", "Email address", "Credit/Debit card"]',
        true,
        NOW(),
        NOW()
    ),
    (
        'b0000000-0000-0000-0000-000000000005',
        'Schengen Visa Application',
        'Schengen',
        'tourist',
        500000, -- 5000 SDG in piastres
        'Complete Schengen visa application assistance for European travel.',
        '["Valid passport (6 months validity)", "3 passport photos", "Bank statements (3 months)", "Employment letter", "Travel insurance", "Flight reservation", "Hotel bookings", "Cover letter"]',
        true,
        NOW(),
        NOW()
    );

-- Insert sample tracking flow template
INSERT INTO tracking_flow_templates (id, name, version, previous_version_id, is_active, created_at, updated_at)
VALUES (
    'c0000000-0000-0000-0000-000000000001',
    'Standard Visa Processing',
    1,
    NULL,
    true,
    NOW(),
    NOW()
);

-- Insert template steps
INSERT INTO tracking_template_steps (id, template_id, name, description, sort_order, is_milestone, notify_user, created_at)
VALUES
    ('d0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001', 'Application Received', 'Your visa application has been received and is being reviewed.', 0, true, true, NOW()),
    ('d0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000001', 'Document Verification', 'Our team is verifying your submitted documents.', 1, false, false, NOW()),
    ('d0000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000001', 'Embassy Submission', 'Your application has been submitted to the embassy.', 2, true, true, NOW()),
    ('d0000000-0000-0000-0000-000000000004', 'c0000000-0000-0000-0000-000000000001', 'Embassy Processing', 'The embassy is processing your visa application.', 3, false, false, NOW()),
    ('d0000000-0000-0000-0000-000000000005', 'c0000000-0000-0000-0000-000000000001', 'Visa Approved', 'Congratulations! Your visa has been approved.', 4, true, true, NOW()),
    ('d0000000-0000-0000-0000-000000000006', 'c0000000-0000-0000-0000-000000000001', 'Ready for Pickup', 'Your visa is ready for pickup at our office.', 5, true, true, NOW());

-- Create wallet balance view (materialized for performance)
CREATE OR REPLACE VIEW wallet_balances AS
SELECT 
    user_id,
    SUM(CASE 
        WHEN type IN ('credit', 'refund', 'adjustment') THEN amount_piastres
        WHEN type = 'debit' THEN -amount_piastres
        ELSE 0
    END) AS balance_piastres
FROM wallet_transactions
GROUP BY user_id;

-- Rollback seed data

-- Drop wallet balances view
DROP VIEW IF EXISTS wallet_balances;

-- Delete template steps
DELETE FROM tracking_template_steps WHERE template_id = 'c0000000-0000-0000-0000-000000000001';

-- Delete tracking templates
DELETE FROM tracking_flow_templates WHERE id = 'c0000000-0000-0000-0000-000000000001';

-- Delete sample services
DELETE FROM services WHERE id IN (
    'b0000000-0000-0000-0000-000000000001',
    'b0000000-0000-0000-0000-000000000002',
    'b0000000-0000-0000-0000-000000000003',
    'b0000000-0000-0000-0000-000000000004',
    'b0000000-0000-0000-0000-000000000005'
);

-- Delete test users
DELETE FROM users WHERE id IN (
    'a0000000-0000-0000-0000-000000000001',
    'a0000000-0000-0000-0000-000000000002'
);

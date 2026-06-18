-- Seed the default "30 Day Access" plan exactly once.
INSERT INTO plans (id, name, duration_days, device_limit, traffic_limit_gb, status)
SELECT '00000000-0000-0000-0000-000000000001', '30 Day Access', 30, 2, NULL, 'active'
WHERE NOT EXISTS (
    SELECT 1 FROM plans WHERE id = '00000000-0000-0000-0000-000000000001'
);

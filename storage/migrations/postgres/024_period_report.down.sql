UPDATE user_companies uc SET permission_ids = array_remove(uc.permission_ids, p.id)
FROM permissions p WHERE p.slug = 'get_period_report';
UPDATE roles r SET permission_ids = array_remove(r.permission_ids, p.id)
FROM permissions p WHERE p.slug = 'get_period_report';
DELETE FROM permissions WHERE slug = 'get_period_report';
DROP INDEX IF EXISTS idx_sch_orders_order_status;

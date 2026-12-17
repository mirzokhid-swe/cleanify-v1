-- Davr hisoboti: buyurtma tarixidan "birinchi marta >=3 holatga o'tgan payt"ni
-- tez topish uchun indeks (indekssiz Yangi Dunyo'da 11 s, indeks bilan ~0,1 s).
CREATE INDEX IF NOT EXISTS idx_sch_orders_order_status
  ON status_change_histories (historyable_id, status)
  WHERE historyable_type = 'orders';

-- "Davr hisoboti" huquqi; manage_all_transactions bor xodim va rollarga
-- avtomatik beriladi (pulni ko'radiganlar).
WITH ins AS (
  INSERT INTO permissions (slug, name, "group", scope)
  VALUES ('get_period_report', 'Davr hisoboti', 'Statistikalar', 'company')
  ON CONFLICT (slug) DO UPDATE SET name = excluded.name RETURNING id
)
UPDATE user_companies uc SET permission_ids = array_append(uc.permission_ids, ins.id)
FROM ins
WHERE (SELECT id FROM permissions WHERE slug = 'manage_all_transactions') = ANY(uc.permission_ids)
  AND NOT (ins.id = ANY(uc.permission_ids));

UPDATE roles r SET permission_ids = array_append(r.permission_ids, p.id)
FROM permissions p
WHERE p.slug = 'get_period_report'
  AND (SELECT id FROM permissions WHERE slug = 'manage_all_transactions') = ANY(r.permission_ids)
  AND NOT (p.id = ANY(r.permission_ids));

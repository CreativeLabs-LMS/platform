-- Jun 2026: replace legacy demo school names with fictional open-source demos.
-- East Acton / Riverside were removed — no real school names without consent.

UPDATE schools SET
  name = 'Maple Grove Demo School',
  slug = 'maple-grove-demo',
  urn = 'DEMO0001',
  local_authority = 'Demo Borough'
WHERE id = 'a0000000-0000-0000-0000-000000000001'
   OR slug IN ('east-acton-primary', 'east-acton');

UPDATE schools SET
  name = 'Cedar Hill Demo School',
  slug = 'cedar-hill-demo',
  urn = 'DEMO0002',
  local_authority = 'Demo Borough'
WHERE id = 'a0000000-0000-0000-0000-000000000002'
   OR slug = 'riverside-primary';

UPDATE users SET
  username = 'cedar.admin',
  display_name = 'Cedar Hill IT Admin'
WHERE username = 'riverside.admin'
  AND school_id = 'a0000000-0000-0000-0000-000000000002';

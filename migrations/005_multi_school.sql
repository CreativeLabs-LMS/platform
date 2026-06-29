-- Multi-school support: ensure slug column and unique index (idempotent).
-- Demo school data lives in 002_seed.sql; legacy names are updated in 010_open_source_demo_schools.sql.

ALTER TABLE schools ADD COLUMN IF NOT EXISTS slug VARCHAR(50);

CREATE UNIQUE INDEX IF NOT EXISTS schools_slug_unique ON schools(slug) WHERE slug IS NOT NULL;

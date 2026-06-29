#!/usr/bin/env bash
# Ensure platform.admin exists (password: teacher123). Safe to re-run.
set -euo pipefail

NAMESPACE="${NAMESPACE:-lms}"
RELEASE="${RELEASE:-lms}"

echo "Checking platform_admins in ${RELEASE}-postgres..."
kubectl exec -n "$NAMESPACE" "deploy/${RELEASE}-postgres" -- \
  psql -v ON_ERROR_STOP=1 -U maths -d maths_lms <<'SQL'
CREATE TABLE IF NOT EXISTS platform_admins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO platform_admins (id, username, password_hash, display_name) VALUES
('f0000000-0000-0000-0000-000000000001', 'platform.admin',
 '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a',
 'Platform Admin')
ON CONFLICT (username) DO UPDATE SET
  password_hash = EXCLUDED.password_hash,
  display_name = EXCLUDED.display_name;

SELECT username, display_name FROM platform_admins;
SQL

echo "Done. Login: platform.admin / teacher123"

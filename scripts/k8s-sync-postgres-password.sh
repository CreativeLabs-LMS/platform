#!/usr/bin/env bash
# Sync Postgres role password to match the Kubernetes secret.
# Required when the PVC was initialized with a different password (e.g. default values.yaml
# before values-prod.yaml was applied).
set -euo pipefail

NAMESPACE="${NAMESPACE:-lms}"
RELEASE="${RELEASE:-lms}"
SECRET="${RELEASE}-secrets"

echo "Reading postgres password from secret ${SECRET} (namespace ${NAMESPACE})..."
PASS="$(kubectl get secret "$SECRET" -n "$NAMESPACE" -o jsonpath='{.data.postgres-password}' | base64 -d)"

if [[ -z "$PASS" ]]; then
  echo "ERROR: empty postgres-password in secret" >&2
  exit 1
fi

echo "Updating role maths inside ${RELEASE}-postgres..."
kubectl exec -n "$NAMESPACE" "deploy/${RELEASE}-postgres" -- \
  psql -v ON_ERROR_STOP=1 -U maths -d maths_lms \
  -c "ALTER USER maths WITH PASSWORD '${PASS//\'/''\'}';"

echo "Restarting backend..."
kubectl rollout restart "deployment/${RELEASE}-backend" -n "$NAMESPACE"
kubectl rollout status "deployment/${RELEASE}-backend" -n "$NAMESPACE" --timeout=120s

echo "Done. Backend should connect with the secret password now."

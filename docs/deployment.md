# Deployment

**Repository:** [github.com/CreativeLabs-LMS/platform](https://github.com/CreativeLabs-LMS/platform)

## Docker Compose (single server)

Suitable for school LAN or development.

```bash
docker compose up --build -d
```

Services:

| Service | Port | Image |
|---|---|---|
| frontend | 5173 → 80 | Built from `./frontend` |
| backend | 8080 | Built from `./backend` |
| postgres | 5432 | `postgres:16-alpine` |
| redis | 6379 | `redis:7-alpine` |

Change `JWT_SECRET` and database passwords before production use.

## Kubernetes (Helm)

### Production (private registry + lms.creativelabs.app)

```bash
make push          # build & push (set REGISTRY_PUSH in Makefile)
make helm-install  # deploy; cluster pulls from localhost:32000
```

Or `make all` for both.

| File | Purpose |
|---|---|
| `helm/values.yaml` | Base chart defaults |
| `helm/values-prod.yaml.example` | Prod template — copy to `values-prod.yaml` (gitignored) |

Ingress host: **lms.creativelabs.app**

### Manual install

```bash
export REGISTRY=your-registry:32000
export VERSION=5.0.0

docker build -t $REGISTRY/maths-lms-backend:$VERSION -f backend/Dockerfile .
docker build -t $REGISTRY/maths-lms-frontend:$VERSION ./frontend
docker push $REGISTRY/maths-lms-backend:$VERSION
docker push $REGISTRY/maths-lms-frontend:$VERSION

helm upgrade --install lms ./helm \
  -f helm/values.yaml \
  -f helm/values-prod.yaml
```

### Configure secrets

Copy the example prod values file and fill in your secrets (this file is **gitignored**):

```bash
cp helm/values-prod.yaml.example helm/values-prod.yaml
```

Generate passwords with:

```bash
openssl rand -base64 48   # jwtSecret
openssl rand -base64 24   # postgresPassword
```

**Important:** Postgres stores the password only on **first PVC init**. If you change `secrets.postgresPassword` in Helm later, the running database still has the old password. Symptoms:

```
FATAL: password authentication failed for user "maths" (SQLSTATE 28P01)
```

**Fix (keeps data):**

```bash
chmod +x scripts/k8s-sync-postgres-password.sh
NAMESPACE=lms RELEASE=lms ./scripts/k8s-sync-postgres-password.sh
```

**Fix (fresh DB — deletes all data):**

```bash
kubectl delete pvc lms-postgres-pvc -n lms
kubectl delete pod -l app=lms-postgres -n lms
# Postgres re-inits with the current secret password; re-run migrations
```

Common cause: ArgoCD applied `values.yaml` defaults (`change-me-in-production`) before `values-prod.yaml` was added, then the secret was updated but the PVC was not.

### Legacy / dev values

Edit `helm/values.yaml` for local testing without the private registry.

### 4. Run migrations

Helm runs migrations automatically via a post-install/post-upgrade Job (`run-migrations.sh` in the backend image). It applies every `migrations/*.sql` file once, tracked in `schema_migrations`.

**If login shows “failed to load schools”**, the database is empty — migrations never ran. Fix:

```bash
# After pushing a new backend image that includes /migrations:
kubectl delete job lms-migrations -n lms --ignore-not-found
# ArgoCD sync / helm upgrade retriggers the job, OR run manually:
kubectl run lms-migrate --rm -i --restart=Never -n lms \
  --image=localhost:32000/maths-lms-backend:5.0.0 \
  --env="POSTGRES_HOST=lms-postgres" \
  --env="POSTGRES_USER=maths" \
  --env="POSTGRES_DB=maths_lms" \
  --env="POSTGRES_PASSWORD=$(kubectl get secret lms-secrets -n lms -o jsonpath='{.data.postgres-password}' | base64 -d)" \
  -- /app/run-migrations.sh
```

Then verify:

```bash
kubectl exec -n lms deploy/lms-postgres -- psql -U maths -d maths_lms -c "SELECT name FROM schools;"
```

Docker Compose still applies SQL on first Postgres boot via `./migrations` mounted to `docker-entrypoint-initdb.d`.

**Upgrading from legacy demo schools:** migration `010_open_source_demo_schools.sql` renames old seeds to fictional **Maple Grove** and **Cedar Hill** demo schools. For a completely fresh seed, wipe the volume:

```bash
docker compose down -v && docker compose up --build
```

### Platform admin (optional, internal)

Separate app for managing schools and school IT admins — **not on public ingress** (ClusterIP only). Disable in Helm if not needed.

| Item | Value |
|------|--------|
| Service | `lms-platform-admin` |
| API | `/api/v1/platform/*` on backend |

Access via port-forward:

```bash
kubectl port-forward -n lms svc/lms-platform-admin 8090:80
# Open http://localhost:8090
```

Seed the platform admin user after migration 009 (see `scripts/k8s-seed-platform-admin.sh`). Change default credentials before any production use.

Create schools and `it_admin` users here; those admins then use the public app at `lms.creativelabs.app`.

## Minimum school server

| | Minimum | Recommended |
|---|---|---|
| CPU | 4 cores | 8 cores |
| RAM | 8 GB | 16 GB |
| Storage | 100 GB SSD | 500 GB SSD |

Supports ~500 pupils with concurrent daily sessions.

## Monitoring

- Scrape `http://<backend>:8080/metrics` with Prometheus
- Health checks: `/healthz` (liveness), `/readyz` (readiness)
- Structured JSON logs via Go `slog` on stdout

Grafana dashboards are not bundled yet — see [gaps-and-limitations.md](./gaps-and-limitations.md).

## Air-gapped schools

An offline air-gap bundle (`platform-v5.0.0-airgap.tar.gz` + `install.sh`) is not included in this repo; use `docker compose` or Helm with a private registry on the school LAN.

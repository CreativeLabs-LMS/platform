# CLabs LMS

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![Live demo](https://img.shields.io/badge/demo-lms.creativelabs.app-purple)](https://lms.creativelabs.app)

Production-ready, **open-source** adaptive maths platform for UK primary schools (Years 1–6). Self-host on your own infrastructure — schools keep full control of pupil data.

**Repository:** [github.com/CreativeLabs-LMS/platform](https://github.com/CreativeLabs-LMS/platform) · **Live demo:** [lms.creativelabs.app](https://lms.creativelabs.app) · **Project site:** [creativelabs.app](https://creativelabs.app)

## Preview

<p align="center">
  <img src="website/Tiger_Happy.svg" alt="CreativeLabs Math mascot" width="140">
  <img src="website/Enjoying_the_fun_time.svg" alt="Children enjoying maths practice" width="420">
  <img src="website/study_online.svg" alt="Study online illustration" width="140">
</p>

<p align="center"><em>Illustrations from the <a href="website/index.html">project website</a> — interactive modules include fraction walls, place-value blocks, MTC drills, and more.</em></p>

## Stack

| Layer | Technology |
|---|---|
| Frontend | React 18 + TypeScript + Vite |
| Canvas | Konva.js (clock module) |
| Drag & Drop | @dnd-kit/core |
| Backend | Go 1.26 + Gin |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Deployment | Docker Compose + Helm 3 |

## Quick Start (Docker)

```bash
git clone https://github.com/CreativeLabs-LMS/platform.git
cd platform
docker compose up --build
```

- **Frontend:** http://localhost:5173
- **API:** http://localhost:8080
- **Health:** http://localhost:8080/healthz

## Demo Accounts

Select **Maple Grove Demo School** on the login screen. Full credential tables in [docs/development.md](./docs/development.md).

| Role | Username | Credential |
|---|---|---|
| Pupil | `alex.j` | PIN `123456` |
| Teacher | `jsmith` | `teacher123` |
| IT Admin | `admin` | `teacher123` |

## Contribute

- **Developers:** [website/contribute-tech.html](./website/contribute-tech.html) — Go, React, Helm, tests
- **Teachers:** [website/contribute-teachers.html](./website/contribute-teachers.html) — curriculum review, pilots, question writing
- **Issues & PRs:** [github.com/CreativeLabs-LMS/platform](https://github.com/CreativeLabs-LMS/platform)

## Local Development

### Backend

```bash
cd backend
export DATABASE_URL=postgres://maths:maths_dev_password@localhost:5432/maths_lms?sslmode=disable
export REDIS_URL=redis://localhost:6379/0
export JWT_SECRET=dev-jwt-secret-change-in-production-min-32-chars
go run ./cmd/server
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Start PostgreSQL and Redis via `docker compose up postgres redis`.

## Features Implemented

### Curriculum Modules (13 interactive components)
- Base 10 / Place Value Blocks
- Fraction Wall
- Number Line Estimator
- Column Method (addition & subtraction)
- Long Multiplication
- BODMAS Sequencer
- Times Tables Rapid Recall
- Analog Clock (Konva canvas)
- Shape Classification Matrix (Carroll diagram)
- Perimeter & Area Grid
- Live Graph Builder
- Pictogram Builder
- Fraction Visualiser

### Backend Services
- JWT auth (8h pupil / 2h staff + refresh tokens)
- Account lockout after 5 failed attempts
- Adaptive engine with EMS scoring (SM-2 hybrid)
- Spaced repetition queue composition (40/30/20/10 split)
- Persistent struggle detection + teacher alerts
- All REST API endpoints (`/api/v1/...`)
- Prometheus metrics at `/metrics`
- Health checks at `/healthz` and `/readyz`

### Dashboards
- Pupil practice session with progress bar
- Constellation badge map + skill progress
- Teacher class overview with EMS table
- Individual pupil drill-down
- Teacher intervention alerts

## Kubernetes Deployment

### Build, push, and install (production)

Private registry on the cluster (`localhost:32000` from nodes). Set `REGISTRY_PUSH` in the Makefile to your build host (see `make push`).

```bash
# Build images and push to registry
make push

# Deploy to Kubernetes (ingress: https://lms.creativelabs.app)
make helm-install
```

Or in one step:

```bash
make all
```

Production settings: copy `helm/values-prod.yaml.example` to `helm/values-prod.yaml` and set your domain, registry, and secrets. Override at deploy time:

```bash
make helm-install VERSION=5.0.1 NAMESPACE=lms
```

### Manual Helm install

```bash
helm upgrade --install lms ./helm \
  -f helm/values.yaml \
  -f helm/values-prod.yaml
```

Access at **https://lms.creativelabs.app** (point DNS to your ingress controller).

## Tests

```bash
make test                 # backend (go test) + frontend (vitest)
cd backend && go test ./...
cd frontend && npm test
```

Backend tests cover adaptive EMS, validation (all 17 UI types), auth/JWT, middleware, MTC assessment, generators, and admin role checks.

## Security & Privacy

- [Privacy / GDPR](./website/privacy.html) — schools self-host and control their own data
- [API error codes](./docs/error-codes.md) — stable `LMS-*` codes for support triage

## Project Structure

```
platform/
├── backend/           Go API + adaptive engine
├── frontend/          React SPA + module registry
├── website/           Marketing site + privacy + contribute pages
├── migrations/        PostgreSQL schema + demo seed data
├── helm/              Kubernetes Helm chart
├── docker-compose.yml Local development stack
```

## Documentation

See the [`docs/`](./docs/) folder:

- [Architecture](./docs/architecture.md)
- [API reference](./docs/api.md)
- [Development guide](./docs/development.md)
- [Deployment](./docs/deployment.md)
- [Curriculum modules](./docs/modules.md)
- [Gaps & limitations](./docs/gaps-and-limitations.md)
- [Error codes](./docs/error-codes.md)

## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0).

You may use, modify, and self-host this software freely. If you run a modified version as a network service, you must release your source code under the same license. Commercial relicensing is not permitted without written permission from the copyright holders.

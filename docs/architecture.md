# Architecture

## Overview

The platform is a **modular monolith** backend with a **component-driven SPA** frontend.

```mermaid
flowchart TB
    subgraph spa["Browser (React SPA)"]
        direction LR
        reg["Module Registry"]
        practice["Practice Session"]
        dash["Teacher Dashboard"]
    end

    subgraph api["Go API (Gin) — :8080"]
        direction LR
        auth["Auth"]
        rate["Rate Limit"]
        handlers["Handlers"]
        validation["Validation"]
        adaptive["Adaptive Engine"]
    end

    pg[("PostgreSQL 16 + JSONB")]
    redis[("Redis queues/stream")]
    metrics["Prometheus scrape /metrics"]

    spa -->|HTTPS / REST| api
    api --> pg
    api --> redis
    api --> metrics
```

## Backend packages

| Package | Responsibility |
|---|---|
| `cmd/server` | HTTP server entrypoint, routing |
| `internal/auth` | JWT, bcrypt PIN/password, refresh tokens, lockout |
| `internal/adaptive` | EMS updates, queue generation, struggle detection |
| `internal/validation` | Per-module answer checking |
| `internal/handlers` | REST handlers for all `/api/v1` routes |
| `internal/middleware` | CORS, JWT auth, role checks, rate limiting |
| `internal/models` | Shared types |
| `internal/redis` | Redis client + key naming |
| `internal/database` | PostgreSQL connection pool |

## Frontend structure

| Path | Responsibility |
|---|---|
| `src/modules/registry.ts` | Maps `ui_component` → React module |
| `src/modules/*` | Interactive question components |
| `src/pages/PracticeSession.tsx` | Session flow, feedback, offline queue |
| `src/pages/TeacherDashboard.tsx` | Class EMS + alerts |
| `src/lib/offline.ts` | IndexedDB cache + sync |
| `src/api/client.ts` | Typed API client |

## Module registry pattern

New question types require:

1. A React component implementing `QuestionProps`
2. Registration in `src/modules/registry.ts`
3. A `validation` case in `backend/internal/validation/validator.go`
4. Seed rows in `interactive_questions` with `question_data.ui_component`

No API or schema changes are needed for new module types.

## Adaptive flow

1. Pupil requests `GET /session/queue`
2. If Redis queue empty → engine builds up to 20 questions (40/30/20/10 EMS bands)
3. Pupil submits `POST /session/answer`
4. Validator checks answer → EMS updated in PostgreSQL
5. Event pushed to Redis stream `answer_events`
6. Next question popped from Redis list

## Data stores

- **PostgreSQL**: users, curriculum, questions, skill ratings, answer events, badges, alerts, sessions
- **Redis**: per-pupil question queue, session metadata, answer event stream

## Security model

| Role | Auth | Session length |
|---|---|---|
| Pupil | 6-digit PIN (bcrypt) | 8 hours |
| Staff | Password (bcrypt) + refresh token | 2 hours |

Role-based middleware gates pupil-only and teacher/admin routes.

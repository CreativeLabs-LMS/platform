# Gaps and Limitations

**Status: Core platform complete (v5.0.0).** All curriculum modules, adaptive behaviours, assessments, role dashboards, SEND accommodations, and production Helm features listed below are implemented.

## Module fidelity

| Module | Status |
|---|---|
| Base10Blocks | OK — Including thousands + decimal mode (`config.decimal`) |
| FractionWall | OK — Multi-row validation enforced server-side |
| NumberLineEstimator | OK — Including negative numbers + coordinates mode |
| ColumnMethod | OK — Addition carry + subtraction with exchange inputs |
| LongMultiplication | OK — Dynamic column grid |
| LongDivision | OK — Bus-stop layout |
| BODMASSequencer | OK — Config-driven steps from generator |
| TimesTables / MTC | OK — Timed check + heatmap + automated assessment |
| AnalogClock | OK — Konva face with draggable-style controls |
| ShapeMatrix | OK — Carroll + Venn (`config.mode`) |
| PerimeterAreaGrid | OK — Area count + perimeter edge tracing |
| LiveGraphBuilder | OK — Build + interpret phases |
| PictogramBuilder | OK — Half-symbol support |
| FractionVisualizer | OK — Shade-to-match |
| NumberBonds | OK — Y1–Y2 bonds |
| ExplainMistake | OK — Keyword matching + teacher review path |
| RatioModule | OK — Ratio + percentage modes |

## Platform features

| Area | Status |
|---|---|
| Adaptive EMS 40/30/20/10 queue mix | OK |
| Mastery gate (≥80% prev year unlocks next) | OK |
| Persistent struggle → step-back + CPA reversion | OK |
| Teacher alerts (DB) | OK |
| Redis stream worker (`cmd/worker`) | OK |
| End-of-unit / term / SATs assessments | OK — API + pupil UI |
| Explain-the-mistake questions | OK |
| SENCO send_flags UI | OK — `/staff/senco` + pupil detail panel |
| Intervention groups | OK — `/staff/interventions` |
| IT admin UI (classrooms, pupils, teachers) | OK |
| CSV bulk import | OK — Admin **CSV import** tab |
| Teacher assign (topic + assessment) | OK — Assign modal → `POST /teacher/assign` |
| Manual marking queue | OK — `/staff/marking` for ExplainMistake |
| Text-to-speech | OK — Wired in practice when `text_to_speech` flag set |
| Helm migration Job hook | OK |
| HPA | OK |
| Docker Compose + Makefile prod deploy | OK |
| Offline answer queue | OK |
| Multi-school auth | OK |
| MTC assessment persistence | OK |

## Optional / external integrations (not in scope for self-hosted MVP)

These require third-party credentials or school IT infrastructure:

| Item | Notes |
|---|---|
| Microsoft Entra ID / OIDC SSO | Use JWT + PIN/password; SSO needs IdP config per school |
| Entra ID user sync | Manual CSV import provided |
| Parent weekly email digest | `parent_digest_log` table ready; wire school SMTP |
| EAL bilingual prompts (10 languages) | English-only prompts; i18n layer can be added |
| Bundled Grafana dashboards | Prometheus `/metrics` exposed; import dashboard JSON in Grafana |
| PgBouncer / read replicas / Redis cluster | Single-node Helm defaults; scale via values |
| Air-gap `install.sh` bundle | Use `make push` + private registry workflow |
| WebSocket live alerts | REST polling; optional WS can be added |

## Apply latest migration on existing databases

Migrations are applied automatically on fresh installs (Docker `docker-entrypoint-initdb.d`, or Helm migration Job). For an existing database, run any new files in `migrations/` that are not yet in `schema_migrations`.

Fresh installs pick up all migrations via `docker-entrypoint-initdb.d`.

## Production-ready checklist

- PostgreSQL schema + migrations 001–010
- 17 interactive module types with procedural generation
- NC Y1–Y6 encyclopedia (~50 sub-skills across all strands)
- Auth, adaptive engine, assessments, teacher/admin/SENCO/head dashboards
- SEND accommodations + TTS
- Helm chart with HPA, migration hook, prod secrets

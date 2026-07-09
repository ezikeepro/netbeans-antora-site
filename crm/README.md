# Webcam Studio CRM

A full-stack CRM for a webcam studio, implementing the technical specification
(*CRM для вебкам студии*, v1.0) with the requested technology stack:

| Layer            | Spec suggested | **This implementation** |
| ---------------- | -------------- | ----------------------- |
| Backend          | NestJS (Node)  | **Go 1.24** (chi, pgx)  |
| Frontend         | React + Vite   | **Next.js 16** (App Router, TS) |
| Primary DB       | PostgreSQL 16  | **PostgreSQL 16**       |
| Cache / sessions | Redis 7        | **Redis 7**             |
| Analytics store  | ClickHouse     | **Elasticsearch 8**     |
| Queue            | Bull (Redis)   | **RabbitMQ**            |
| Orchestration    | K8s / Swarm    | **Docker + Helm + Kubernetes** |
| Extension        | Chrome MV3     | **Chrome MV3**          |

## Architecture

```
                         ┌─────────────┐     WebSocket (bell)
  Browser Extension ───► │             │◄────────────────────── Next.js frontend
  (token collector)      │   Go API    │  REST /api/v1/*
                         │  (cmd/api)  │
                         └──────┬──────┘
                                │ publish notification jobs
        ┌───────────────────────┼───────────────────────────┐
        ▼                       ▼                            ▼
   PostgreSQL              RabbitMQ  ──►  Go worker (cmd/worker)
   (source of truth)                        ├─ cron: late / no-show / reminders
        ▲                                    ├─ deliver: in-app, Telegram, email
        │                                    └─ bridge live events ─► Redis Pub/Sub ─► API WS hub
   Elasticsearch  ◄── best-effort shift indexing (analytics/search)
   Redis          ◄── cache + WS bridge
```

- **`cmd/api`** — HTTP + WebSocket server. Owns the request surface and the live
  notification hub. Publishes notification jobs to RabbitMQ.
- **`cmd/worker`** — Consumes notification jobs and runs the cron scheduler.
  Delivers across channels and bridges live events back to the API's WebSocket
  hub via Redis pub/sub (so the two processes stay decoupled).

## Quick start (Docker Compose)

```bash
cd crm
cp .env.example .env          # optional; compose has sane dev defaults
docker compose up --build
```

Then open:

- Frontend: http://localhost:3000
- API health: http://localhost:8080/healthz
- RabbitMQ console: http://localhost:15672 (guest/guest)

A default admin is seeded on first boot:

```
email:    admin@webcam-crm.local
password: admin12345
```

## Local development (without Docker)

Backend:

```bash
cd crm/backend
# point env vars at your local Postgres/Redis/RabbitMQ/Elasticsearch
go run ./cmd/api      # in one terminal
go run ./cmd/worker   # in another
```

Frontend:

```bash
cd crm/frontend
npm install
npm run dev           # http://localhost:3000, proxies /api to :8080
```

## Modules (mapped to the spec)

| Spec §  | Feature | Where |
| ------- | ------- | ----- |
| 2.1     | JWT + refresh (httpOnly cookie), RBAC 4 roles | `internal/auth`, `internal/middleware` |
| 2.2     | Studio structure CRUD, producer scoping, operator move | `internal/store`, `internal/handlers/{producers,operators,models}.go` |
| 2.3     | Weekly shifts, Sunday deadline lock, copy-week | `internal/handlers/shifts.go`, `frontend/app/(dashboard)/schedule` |
| 2.4     | Chrome extension token collector | `extension/` |
| 2.5     | Studio/producer dashboards, operator card, analytical table, CSV export | `internal/store/analytics.go`, `frontend/app/(dashboard)/{dashboard,analytics,operators}` |
| 2.6 / 7 | Notifications: in-app WS, Telegram, email; cron late/no-show/reminders | `internal/services`, `internal/scheduler` |
| 4       | PostgreSQL schema | `internal/database/migrations/0001_init.sql` |
| 5       | REST API | `internal/server/router.go` |

## API surface

All under `/api/v1`. Access token in `Authorization: Bearer …`; refresh token in
an httpOnly cookie.

```
POST   /auth/login | /auth/refresh | /auth/logout
GET/PATCH /users/me
GET/POST/GET/PATCH/DELETE /producers[/:id]
GET/POST /operators   PATCH/DELETE /operators/:id
POST   /operators/:id/move          (admin: reassign producer)
POST   /operators/:id/api-key       (issue extension key)
GET    /operators/:id/stats
GET/POST /models   PATCH/DELETE /models/:id
GET    /shifts?week=2026-W20&producerId=
GET    /shifts/active               (extension: operator's current shift)
POST   /shifts     POST /shifts/copy-week
PATCH/DELETE /shifts/:id
POST   /shifts/:id/start | /end
POST   /shifts/:id/tokens           (extension, X-API-Key auth)
POST   /shifts/:id/tokens-manual    (fallback manual entry)
GET    /analytics/studio | /producer/:id | /operator/:id | /leaderboard
GET    /analytics/export/operators.csv
GET    /notifications   PATCH /notifications/:id/read | /read-all
GET    /ws?token=…                  (WebSocket, in-app notifications)
```

## Browser extension

Load `crm/extension/` as an unpacked extension (Manifest V3). In the popup, set
the CRM API base URL, the operator API key (issued via
`POST /operators/:id/api-key`), and the active shift id. The content script
watches each platform's token counter (versioned selectors in
`src/selectors.js`), and the background worker debounces and flushes readings to
`POST /shifts/:id/tokens` every 5 minutes or on a >50-token jump, with retry
buffering in `chrome.storage.local`.

## Kubernetes / Helm

```bash
# Backing services for a dev cluster (Postgres/Redis/RabbitMQ/Elasticsearch):
kubectl apply -f crm/deploy/k8s/backing-services.yaml

# App (api + worker + frontend + ingress):
helm upgrade --install crm crm/deploy/helm/webcam-crm \
  --namespace webcam-crm \
  --set secrets.jwtSecret=$(openssl rand -hex 32) \
  --set ingress.host=crm.yourdomain.com
```

Images are built by the `crm-ci` GitHub Actions workflow
(`.github/workflows/crm-ci.yml`): `go build/vet/test`, `next build`, and Docker
image builds for api/worker/frontend.

## Notes & scope

- Token→USD conversion uses a single tunable rate (`internal/store/util.go`).
- The worker runs a single replica so cron fires once; scale it with leader
  election if needed.
- Elasticsearch indexing is best-effort and never blocks the Postgres write
  path — search degrades gracefully if the cluster is down.
- Two-factor auth, PWA, and PDF reports (spec phase 3) are out of scope for this
  build but the auth and analytics layers leave room for them.

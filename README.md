# Reddit-like Platform — Go Microservices Monorepo

An educational, production-oriented platform for a Reddit-like community site:
**eight independent Go microservices** behind an API gateway, plus a small
**vanilla-JS web frontend** served by Nginx and a **development API LOG** panel
that shows the real requests flowing through the gateway. Each service follows
Clean Architecture, owns its own PostgreSQL database (database-per-service), and
communicates with the others over synchronous HTTP/REST only.

> No message brokers — only `net/http` and the lightweight
> [`chi`](https://github.com/go-chi/chi) router. The frontend uses plain
> HTML/CSS/JavaScript with no frameworks, CDNs or external resources, so it runs
> fully offline.

**Open the app at [http://localhost:3000](http://localhost:3000).**

---

## Table of Contents

1. [Architecture](#architecture)
2. [Services](#services)
3. [API Reference](#api-reference)
4. [OpenAPI / Swagger (per service)](#openapi--swagger-per-service)
5. [Authentication flow](#authentication-flow)
6. [Web frontend](#web-frontend)
7. [API LOG (development only)](#api-log-development-only)
8. [Getting started (Docker)](#getting-started-docker)
9. [Running a service locally](#running-a-service-locally)
10. [Project layout](#project-layout)
11. [Design decisions](#design-decisions)

---

## Architecture

```text
                        ┌───────────────────────┐
   client ── HTTP ───►  │      api-gateway      │  (port 8080)
                        │  JWT validation +     │
                        │  reverse proxy        │
                        └──────────┬────────────┘
                                   │ injects X-User-ID
        ┌───────────────┬──────────┼──────────┬───────────────┬──────────────┐
        ▼               ▼          ▼          ▼               ▼              ▼
  auth-service   subreddit-svc  post-svc  comment-svc    vote-svc    notification-svc
    :8081          :8082        :8083       :8084         :8085          :8086
        │               │          │          │               │              │
        └───────────────┴──────────┴──────────┴───────────────┴──────────────┘
                                   │
                          ┌────────▼─────────┐        media-service :8087
                          │  PostgreSQL 16   │        (mounted upload volume)
                          │  8 isolated DBs  │
                          └──────────────────┘
```

- **api-gateway** is the single external API entrypoint. It routes public endpoints
  without authentication and, for protected endpoints, verifies the `Authorization:
  Bearer <token>` header, extracts the user id from the JWT claims and forwards the
  request downstream with a trusted `X-User-ID` header.
- **frontend** (Nginx) is the only port a browser talks to (`:3000`). It serves the
  static app and reverse-proxies `/api/...` to `api-gateway:8080`, stripping the
  `/api` prefix. Because the browser only ever sees one origin, **no CORS is needed**.
- Every downstream service trusts `X-User-ID` and never re-verifies the JWT.
- `comment-service` synchronously calls `notification-service` via
  `POST /internal/notifications` when a comment is created.

---

## Services

| Service | Port | Database | Responsibility |
|---------|------|----------|----------------|
| `api-gateway` | 8080 | `gateway_db` (reserved) | Reverse proxy, JWT validation, `X-User-ID` injection |
| `auth-service` | 8081 | `auth_db` | Registration, login, JWT issuance, profile |
| `subreddit-service` | 8082 | `subreddit_db` | Communities and membership |
| `post-service` | 8083 | `post_db` | Text/link posts |
| `comment-service` | 8084 | `comment_db` | Nested comments, notifies post author |
| `vote-service` | 8085 | `vote_db` | Up/down votes and score aggregation |
| `notification-service` | 8086 | `notification_db` | User notifications |
| `media-service` | 8087 | `media_db` | Image uploads and static serving |
| `frontend` | 3000 | — | Nginx: serves the web UI, proxies `/api` to the gateway |

Each Go module lives under `services/<name>` with the standard Clean Architecture
layout:

```text
cmd/server/main.go            # composition root / dependency wiring
internal/domain/              # entities, DTOs, interfaces (repository + usecase)
internal/usecase/             # business logic
internal/repository/          # PostgreSQL persistence (database/sql + pgx)
internal/delivery/http/       # HTTP handlers, routing, JSON serialization
internal/config/              # environment configuration
```

---

## API Reference

All external traffic goes through the gateway on **`http://localhost:8080`**.
Protected routes require `Authorization: Bearer <jwt>` and the gateway injects
`X-User-ID` downstream.

### Auth — `auth-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/register` | public | Create an account `{username,email,password}` |
| POST | `/login` | public | `{username|email,password}` → `{token,user}` |
| GET | `/me` | protected | Current user profile |

### Subreddits — `subreddit-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/subreddits` | public | List communities |
| POST | `/subreddits` | protected | Create `{name,description}` |
| POST | `/subreddits/{id}/join` | protected | Subscribe the current user |

### Posts — `post-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/posts` | protected | Create `{subreddit_id,title,content,url}` |
| GET | `/posts/{id}` | public | Fetch a single post |
| GET | `/subreddits/{id}/posts` | public | List posts in a subreddit |

### Comments — `comment-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/posts/{id}/comments` | protected | Create `{content,parent_id?}` |
| GET | `/posts/{id}/comments` | public | List comments for a post |

### Votes — `vote-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/votes` | protected | `{target_type, target_id, direction}` (`1`/`-1`/`0`) |
| GET | `/votes/{target_type}/{target_id}` | public | `{upvotes,downvotes,score}` |

### Notifications — `notification-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/notifications` | protected | Notifications for `X-User-ID` |
| POST | `/internal/notifications` | internal | Register an event (called by other services) |

### Media — `media-service`
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/media/upload` | protected | `multipart/form-data` field `file` |
| GET | `/media/{filename}` | public | Serve the stored image |

---


## OpenAPI / Swagger (per service)

Спецификации [OpenAPI 3.0.3](https://spec.openapis.org/oas/v3.0.3) для каждого
микросервиса находятся в каталоге [`docs/openapi`](./docs/openapi/):

| Файл | Сервис |
|------|--------|
| [`api-gateway.yaml`](./docs/openapi/api-gateway.yaml) | Единая внешняя точка входа (прокси, JWT, dev-журнал) |
| [`auth-service.yaml`](./docs/openapi/auth-service.yaml) | Регистрация, вход, JWT, профиль |
| [`subreddit-service.yaml`](./docs/openapi/subreddit-service.yaml) | Сообщества и членство |
| [`post-service.yaml`](./docs/openapi/post-service.yaml) | Посты |
| [`comment-service.yaml`](./docs/openapi/comment-service.yaml) | Комментарии |
| [`vote-service.yaml`](./docs/openapi/vote-service.yaml) | Голосование и рейтинг |
| [`notification-service.yaml`](./docs/openapi/notification-service.yaml) | Уведомления |
| [`media-service.yaml`](./docs/openapi/media-service.yaml) | Загрузка/раздача файлов |

Как посмотреть спецификацию (Swagger Editor, Redocly, Swagger UI, Postman) —
см. [`docs/openapi/README.md`](./docs/openapi/README.md).

## Authentication flow

1. `POST /register` creates the user with a `bcrypt`-hashed password.
2. `POST /login` verifies the password and returns an HS256 JWT signed with
   `JWT_SECRET`. Claims: `sub` (user id), `username`, `email`, `iat`, `exp`.
3. The client sends `Authorization: Bearer <token>` on protected calls.
4. The **gateway** validates the signature/expiry, extracts `sub`, strips any
   client-supplied `X-User-ID` and injects the verified one before proxying.
5. Downstream services read `X-User-ID` directly.

The gateway and `auth-service` share the same `JWT_SECRET` value.

---

## Getting started (Docker)

Prerequisites: Docker + Docker Compose v2.

```bash
cd reddit-microservices
docker compose up --build
```

This starts PostgreSQL (with all eight databases created by
`init-scripts/01-init-dbs.sql` on first boot) and all eight services. The gateway
is reachable at `http://localhost:8080`.

### Smoke test

```bash
# 1. register
curl -s -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"secret123"}'

# 2. login -> capture the token
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123"}' | jq -r .token)

# 3. create a subreddit
curl -s -X POST http://localhost:8080/subreddits \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"golang","description":"All things Go"}'

# 4. list subreddits
curl -s http://localhost:8080/subreddits
```

To reset everything (drop the databases and volumes):

```bash
docker compose down -v
```

---

## Running a service locally

Each service is an independent Go module joined by the root `go.work`, so your IDE
and `go build` resolve every module automatically.

```bash
# Each service is its own module; build any of them directly:
go build ./services/auth-service/...
# ...or iterate over all eight modules from the repo root:
foreach ($m in Get-ChildItem ./services -Directory) { go build "./services/$($m.Name)/..." }

# Run one service against a local PostgreSQL, e.g. auth-service:
cd services/auth-service
DATABASE_URL="postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable" \
JWT_SECRET="dev-secret" go run ./cmd/server
```

### Environment variables

| Variable | Used by | Default |
|----------|---------|---------|
| `PORT` | all | service-specific |
| `DATABASE_URL` | stateful services | local DSN per service |
| `JWT_SECRET` | auth-service, api-gateway | `dev-secret-change-me` |
| `JWT_EXPIRATION_HOURS` | auth-service | `24` |
| `AUTH_SERVICE_URL` … | api-gateway | `http://localhost:<port>` |
| `POST_SERVICE_URL` | comment-service | `http://localhost:8083` |
| `NOTIFICATION_SERVICE_URL` | comment-service | `http://localhost:8086` |
| `STORAGE_PATH` | media-service | `./uploads` |
| `MAX_UPLOAD_MB` | media-service | `10` |

---

## Project layout

```text
reddit-microservices/
├── docker-compose.yml
├── go.work                       # Go workspace joining all 8 modules
├── init-scripts/
│   └── 01-init-dbs.sql           # creates the 8 isolated databases + schemas
└── services/
    ├── api-gateway/
    ├── auth-service/
    ├── subreddit-service/
    ├── post-service/
    ├── comment-service/
    ├── vote-service/
    ├── notification-service/
    └── media-service/
```

---

## Design decisions

- **Database-per-service.** One PostgreSQL container, eight isolated databases.
  Services never read each other's tables; cross-service data is fetched over HTTP.
- **Synchronous HTTP only.** Simple, debuggable, and matches the spec. The
  comment → notification call is best-effort: a notification failure is logged but
  never fails comment creation.
- **Trust boundary at the gateway.** JWTs are verified once; downstream services
  trust `X-User-ID`. The gateway always strips any client-supplied `X-User-ID`.
- **Raw SQL, no ORM.** Thin repositories over `database/sql` with the `pgx` driver.
- **Clean Architecture.** Domain interfaces keep the usecase layer independent of
  HTTP and PostgreSQL; each layer is swappable and unit-testable.
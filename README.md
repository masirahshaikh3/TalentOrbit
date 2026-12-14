# TalentOrbit

**Recruitment & career management platform — Phase 3 (profiles, CVs, jobs, applications).**

TalentOrbit serves two audiences: **candidates** who manage profiles, CVs, job searches and
applications, and **recruiters** who publish jobs, discover candidates and run hiring pipelines.
Phase 1 laid the production-oriented foundation; Phase 2 added **PostgreSQL persistence** and a
**real authentication system**; Phase 3 puts the whole domain on PostgreSQL too — candidate
profiles, CV upload with text and skill extraction, recruiter job listings, job search,
applications and the hiring pipeline — with no mock data and no simulated responses anywhere in
the UI.

> **Status:** Phase 3 is live end to end: 118 Go tests, type-checked and bundled frontend,
> 15 SSR route checks, 76 live API checks and 19 real-browser checks all pass.
> AI-assisted parsing and ranking remain future work — extraction today is deterministic Go
> behind a pluggable interface.

---

## Contents

- [Architecture](#architecture)
- [Repository structure](#repository-structure)
- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [Environment variables](#environment-variables)
- [Authentication](#authentication)
- [API reference](#api-reference)
- [Database & migrations](#database--migrations)
- [Commands cheat sheet](#commands-cheat-sheet)
- [Tests & verification](#tests--verification)
- [Security notes](#security-notes)
- [Roadmap](#roadmap)

---

## Architecture

```
                       ┌──────────────────────────────┐
   Browser             │  frontend/  React + TS + Vite │
   :5173  ───────────► │  AuthProvider, guards, forms  │
                       └──────────────┬───────────────┘
                                      │  fetch  credentials:"include"
                                      │  CORS allow-list + CSRF Origin check
                                      ▼
                       ┌──────────────────────────────┐
                       │  backend/  Go (net/http)      │
   :8080  ◄─────────── │  /api/v1/auth/*, JWT + Argon2id│
                       │  RequireAuth / RequireRole    │
                       └──────────────┬───────────────┘
                                      │  pgx/v5 connection pool
                                      ▼
                       ┌──────────────────────────────┐
                       │  PostgreSQL 16                │
   :5432/:5433 ◄────── │  database/migrations/*.sql    │
                       └──────────────────────────────┘

                       ┌──────────────────────────────┐
   :8000  ◄─────────── │  ai-service/  FastAPI          │
                       │  health now, CV parsing later │
                       └──────────────────────────────┘
```

Design decisions:

| Concern | Choice | Why |
| --- | --- | --- |
| Go routing | stdlib `net/http` + method-aware `ServeMux` | Zero extra dependencies, maintained with the toolchain |
| Database driver | `jackc/pgx/v5` + `pgxpool` | Actively maintained, connection pooling, PostgreSQL-native types |
| Config | Environment variables, validated at startup | 12-factor, no secrets in code |
| Passwords | **Argon2id** (`x/crypto/argon2`), PHC strings | Memory-hard, winner of the Password Hashing Competition |
| Tokens | Short-lived access JWT (15 m) + rotating refresh JWT (7 d) | Limits the blast radius of a leaked token |
| Session storage | `sessions` table storing the **SHA-256** of the refresh token | Real server-side revocation; a DB leak is not replayable |
| Transport | `HttpOnly` cookies — `SameSite=None; Secure` in production, `SameSite=Lax` in development | Tokens invisible to JavaScript; still sent to a separately hosted frontend |
| CSRF | Required, allow-listed `Origin` check (+ `SameSite=Lax` in development) | Forged state-changing requests are rejected before they reach a handler |
| Errors | Single JSON envelope `{"error":{code,message,request_id}}` | Machine-readable and traceable |
| Migrations | Ordered SQL files + `schema_migrations` checksums | Refuses to silently diverge if a applied file changes |
| Frontend data | Every dashboard fetches the Go API (`useAsync` + loading/empty/error states) | No simulated responses; a success state only appears after the server confirms it |
| CV storage | Files on disk under `UPLOAD_DIR` with server-generated UUID names | The original file name never decides a path, so traversal is impossible |
| Skill extraction | Text extraction in Go + pluggable `SkillExtractor` (dictionary matcher today) | An AI model can replace the matcher without touching handlers or storage |
| AI service | FastAPI + Pydantic, stdlib config | Ready for NLP/ML without paid APIs |

## Repository structure

```
TalentOrbit/
├── backend/                      Go API (module: talentorbit)
│   ├── cmd/server/main.go        entrypoint: config → store → migrate → router → shutdown
│   └── internal/
│       ├── auth/                 Argon2id hashing, JWT issue/parse, session cookies
│       ├── config/               .env loading + validation
│       ├── cvfiles/              upload directory, UUID file names, owner-checked reads
│       ├── extract/              PDF/DOCX text extraction (ledongthuc/pdf + stdlib zip)
│       ├── handlers/             auth, profile, skills, CV, job, application + dashboard endpoints
│       ├── httpx/                JSON + structured error helpers
│       ├── migrate/              safe SQL migration runner (checksums, transactions)
│       ├── server/               router, CORS, CSRF, logging, RequireAuth/RequireRole
│       ├── store/                pgx pool: auth + domain repositories (5 store interfaces)
│       └── testutil/             in-memory AuthStore + DomainStore used by the HTTP tests
├── frontend/                     React 19 + TypeScript + Vite + Tailwind v4
│   └── src/
│       ├── components/           ui/, auth/, dashboard/, profile/, jobs/
│       ├── pages/                landing, auth, 404, candidate/, recruiter/
│       └── lib/                  api client (credentials:include), auth context, useAsync, guards
├── ai-service/                   FastAPI service (app/api, app/core, app/schemas, app/services)
├── scripts/                      live end-to-end suites: e2e_api.sh, e2e_browser.mjs
├── database/migrations/          0001…0011 (+ .down.sql each)
├── docker-compose.yml            optional local PostgreSQL 16
├── Makefile                      common tasks (api, ai, frontend, migrate, check…)
├── .env.example                  environment template — copy to .env
└── README.md
```

## Prerequisites

| Tool | Version used | Notes |
| --- | --- | --- |
| Go | 1.27+ | `go version` |
| Node.js | 24 (>= 20.19) | `node -v` |
| Python | 3.10+ (tested on 3.14) | `python3 --version` |
| PostgreSQL | 16+ | **either** Docker **or** a local install |
| `psql` | 16+ | only for the manual `make migrate` target |
| GNU Make | optional | all commands also run directly |

Docker is **not** required: the API applies migrations itself at startup, and `make migrate`
can talk to any PostgreSQL reachable over `DATABASE_URL`.

## Quick start

### 0. Configure the environment

```bash
cp .env.example .env      # then edit values — never commit .env
```

Minimum required values: `DATABASE_URL` and `JWT_SECRET` (generate one with
`openssl rand -base64 48`). The Go API reads `.env` automatically; real environment
variables always take precedence over the file.

### 1. PostgreSQL

**Option A — Docker Compose**

```bash
docker compose up -d          # or: make db-up
docker compose ps             # wait until healthcheck reports "healthy"
```

**Option B — local PostgreSQL (no Docker)**

```bash
# macOS with Homebrew:
brew install postgresql@16
brew services start postgresql@16

# create the role and database the app will use
psql -U "$USER" -d postgres -c "CREATE ROLE talentorbit LOGIN PASSWORD 'change-me-locally';"
psql -U "$USER" -d postgres -c "CREATE DATABASE talentorbit OWNER talentorbit;"
```

Point `.env` at it:

```dotenv
DATABASE_URL=postgres://talentorbit:change-me-locally@127.0.0.1:5432/talentorbit?sslmode=disable
```

> **Port conflicts:** if something else already owns port 5432 (another PostgreSQL,
> for example a Postgres.app or `/Library/PostgreSQL` install), give the new cluster its
> own port instead of touching the existing one:
> `echo "port = 5433" >> /opt/homebrew/var/postgresql@16/postgresql.conf`
> then use `...@127.0.0.1:5433/talentorbit?sslmode=disable` in `DATABASE_URL`.
> Check readiness with `pg_isready -p 5433`.

**Apply migrations** — either let the API do it (default, `AUTO_MIGRATE=true`), or run them
manually:

```bash
make migrate                # psql against DATABASE_URL, no Docker needed
make migrate-docker         # or through docker compose
```

### 2. Go API

```bash
make api                      # http://localhost:8080
# or:
go run ./backend/cmd/server
```

Startup logs show the migrations that were applied, then
`talentorbit-api listening`. If PostgreSQL is unreachable the process exits with a clear
error rather than serving unauthenticated requests.

### 3. Python AI service

```bash
cd ai-service
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
.venv/bin/uvicorn app.main:app --reload --host 0.0.0.0 --port 8000
# or from the repo root: make ai
```

### 4. Frontend

```bash
cd frontend
npm install
npm run dev                   # http://localhost:5173
# or from the repo root: make frontend
```

Open <http://localhost:5173> and **create an account** (candidate or recruiter). The
dashboards are protected: you are sent to `/login` until you sign in, and each workspace
only accepts its own role.

- Candidate workspace: <http://localhost:5173/candidate>
- Recruiter workspace: <http://localhost:5173/recruiter>

The top bar of each dashboard pings `GET /api/v1/health` on the Go API, so you get a live
**API online / API offline** indicator while developing.

## Environment variables

Defined in [`.env.example`](.env.example) (no real credentials):

| Variable | Default | Used by | Purpose |
| --- | --- | --- | --- |
| `PORT` | `8080` | Go API | HTTP listen port (binds `0.0.0.0`) |
| `APP_ENV` | `development` | Go API, AI service | `development` \| `production` |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | Go API | CORS **and CSRF** origin allow-list |
| `SHUTDOWN_TIMEOUT_SECONDS` | `10` | Go API | Graceful shutdown budget |
| **`DATABASE_URL`** | — (**required**) | Go API | PostgreSQL connection string |
| `JWT_SECRET` | — (**required**) | Go API | HS256 signing key, min 32 chars |
| `ACCESS_TOKEN_TTL` | `15m` | Go API | Access-token lifetime |
| `REFRESH_TOKEN_TTL` | `168h` | Go API | Refresh-token lifetime (7 days) |
| `COOKIE_SECURE` | `APP_ENV == production` | Go API | Force `Secure` on session cookies |
| `AUTO_MIGRATE` | `true` | Go API | Apply pending migrations at startup |
| `MIGRATIONS_DIR` | `database/migrations` | Go API | Where the SQL files live |
| `DB_MAX_CONNS` / `DB_MIN_CONNS` | `10` / `2` | Go API | pgx pool bounds |
| `DB_CONN_MAX_LIFETIME` | `1h` | Go API | Max pooled connection age |
| `DB_CONN_MAX_IDLE_TIME` | `15m` | Go API | Max idle time before recycling |
| `DB_HEALTH_TIMEOUT` | `2s` | Go API | Readiness ping timeout for `/api/v1/health` |
| `UPLOAD_DIR` | `var/uploads/cvs` | Go API | Where uploaded CV files are stored (created at startup) |
| `STATIC_DIR` | *(empty — disabled)* | Go API | Built frontend (`frontend/dist`) to serve from the same origin |
| `AI_SERVICE_PORT` | `8000` | AI service | HTTP listen port |
| `POSTGRES_USER` / `POSTGRES_DB` | `talentorbit` | Docker Compose | Database bootstrap |
| `POSTGRES_PASSWORD` | *(must be set)* | Docker Compose | Required — Compose fails fast if missing |
| `POSTGRES_PORT` | `5432` | Docker Compose | Host port mapping |
| `VITE_API_BASE_URL` | dev: `http://localhost:8080`, build: *(same-origin)* | Frontend (build-time) | API base URL; unset in a production build → relative URLs |

## Authentication

### Flow

1. **Register / login** → the API hashes the password with Argon2id, creates a `sessions`
   row, and returns the user plus **two cookies**:
   - `to_access` — a 15-minute HS256 JWT, `Path=/`, `HttpOnly`, `SameSite=None; Secure`
   - `to_refresh` — a 7-day JWT, `Path=/api/v1/auth`, `HttpOnly`, `SameSite=None; Secure`

   Production cookies use `SameSite=None; Secure` so a frontend on another origin
   (`https://…-frontend.onrender.com` → `https://…-api.onrender.com`) still attaches them to
   every `fetch` — with `SameSite=Lax` the browser would only send them on top-level
   navigations and an authenticated `GET /auth/me` would arrive cookie-less and answer `401`.
   Local development keeps `SameSite=Lax`, where `localhost:5173` → `localhost:8080` is
   same-site and browsers reject `SameSite=None` without `Secure`.
2. **Every request** carries `credentials: "include"`. The middleware parses the access
   cookie, then checks the **`sessions` row still exists** — so logout revokes access
   immediately, before the token would otherwise expire.
3. **Refresh** (`POST /api/v1/auth/refresh`) rotates the refresh token and rewrites the
   stored SHA-256 digest. Presenting a refresh token whose digest no longer matches revokes
   the whole session (token-reuse detection).
4. **Logout** deletes the session row and expires both cookies.
5. The frontend `AuthProvider` restores the session on page load from `/auth/me`,
   transparently retrying once through `/auth/refresh` when the access token has expired.

### Roles and authorisation

Two roles exist: `candidate` and `recruiter`, enforced by a reusable middleware:

```go
Protect(store, tokens, logger)                    // any signed-in user  → /auth/me
Protect(store, tokens, logger, store.RoleCandidate) // candidate only   → /candidate/summary
Protect(store, tokens, logger, store.RoleRecruiter) // recruiter only   → /recruiter/summary
```

A mismatched role gets `403 forbidden`; the frontend additionally redirects the user to
their own workspace, so nobody can browse a dashboard that is not theirs.

### CSRF and CORS

- `Access-Control-Allow-Credentials: true` with an **exact origin echo** (never `*`).
- Every state-changing request (POST/PUT/PATCH/DELETE) must carry an `Origin` header that is
  on `CORS_ALLOWED_ORIGINS`, otherwise it is refused with `403 csrf_failed` before reaching
  a handler. Browsers always send `Origin` on these requests; a cross-site page cannot forge
  it. Because production cookies are `SameSite=None; Secure` (required for cross-origin
  requests to carry them at all), this allow-list is the primary CSRF layer in production;
  development cookies keep `SameSite=Lax` as a second, independent layer.

### Same-origin deployment and mobile browsers

Session cookies only survive when the page and the API share a **site**. On two
hosts under `*.onrender.com` — a **public-suffix** domain — every frontend→API
request is cross-site, so the cookies are *third-party* cookies: Safari/iOS
blocks them outright (Intelligent Tracking Prevention) and mobile Chrome
restricts them too. Login still returns `200` (the response body carries the
user) but the `Set-Cookie` is discarded, so every later request arrives
cookie-less and answers `401`. Desktop Chrome still accepts third-party
cookies by default, which is why the identical build works there. The failure
is visible in the logs as `msg="authentication failed"` with
`reason="missing_access_cookie"` at `INFO` — never the cookie value itself.

The fix is topology, not cookie flags:

- Build the frontend **without** `VITE_API_BASE_URL` and start the API with
  `STATIC_DIR=frontend/dist`. The Go server then serves the UI from its own
  origin: `/` and every client route (deep links such as
  `/candidate/dashboard`) return the app shell, `/api/...` keeps the JSON API,
  unknown API paths still answer the structured `404`, content-hashed assets
  are cached `immutable`, and the shell is `no-cache` so redeploys show up
  immediately.
- Requests become same-origin → cookies are first-party → no browser setting
  has to be changed by any user. `SameSite=None; Secure` is kept, so a split
  two-service deployment on a custom domain (same-site subdomains) continues
  to work as well.
- `CORS_ALLOWED_ORIGINS` must list the origin users actually visit: it drives
  both CORS headers and the CSRF `Origin` check on state-changing requests.

`STATIC_DIR` is empty by default — an API-only deployment behaves exactly as
before, and a missing build answers `500 static_not_ready` instead of a blank
page while the API keeps working.

## API reference

### Health (public)

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Process liveness: status, version, environment, uptime |
| `GET` | `/api/v1/health` | Versioned API health **including a PostgreSQL ping** (`database.latency_ms`) |
| `OPTIONS` | any | CORS preflight (allowed origins only) |

### Authentication

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | public | Create an account and start a session → `201` |
| `POST` | `/api/v1/auth/login` | public | Verify credentials, start a session → `200` |
| `POST` | `/api/v1/auth/logout` | public | Revoke the session, clear cookies → `204` (idempotent) |
| `POST` | `/api/v1/auth/refresh` | refresh cookie | Rotate tokens, renew cookies → `200` |
| `GET` | `/api/v1/auth/me` | session | Current account → `200` |
| `GET` | `/api/v1/candidate/summary` | **candidate** | Own account + active session count |
| `GET` | `/api/v1/recruiter/summary` | **recruiter** | Own account + active session count |

**Request** — `POST /api/v1/auth/register`:

```json
{
  "full_name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "correct horse 9",
  "confirm_password": "correct horse 9",
  "role": "candidate"
}
```

**Response** — `201 Created` (plus the two `Set-Cookie` headers):

```json
{
  "user": {
    "id": 1,
    "role": "candidate",
    "full_name": "Ada Lovelace",
    "email": "ada@example.com",
    "email_verified": false,
    "created_at": "2026-01-01T10:00:00Z"
  },
  "expires_in": 900
}
```

The password hash is **never** serialised — `UserView` has no field for it.

### Candidate profile

All candidate routes require the `candidate` role; every query is scoped to the
caller's `user_id`, so another candidate's rows read as `404 not_found`.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/candidate/profile` | Profile + experience + education + skills + `cv_count` + `completion` |
| `PUT` | `/api/v1/candidate/profile` | Create or fully replace the profile row → `200` |
| `POST` | `/api/v1/candidate/profile/experience` | Append a work-history entry → `201` |
| `PUT` | `/api/v1/candidate/profile/experience/{id}` | Update one of your entries → `200` |
| `DELETE` | `/api/v1/candidate/profile/experience/{id}` | Delete one of your entries → `204` |
| `POST` | `/api/v1/candidate/profile/education` | Append an education entry → `201` |
| `PUT` | `/api/v1/candidate/profile/education/{id}` | Update one of your entries → `200` |
| `DELETE` | `/api/v1/candidate/profile/education/{id}` | Delete one of your entries → `204` |

**Response** — `GET /api/v1/candidate/profile`:

```json
{
  "profile": { "headline": "Compiler engineer", "summary": "…", "location": "Manchester, UK",
    "portfolio_url": "", "open_to_work": true, "desired_roles": ["Backend Engineer"],
    "work_mode": "Remote", "notice_period": "1 month",
    "salary_min": 70000, "salary_max": 90000, "salary_currency": "GBP",
    "updated_at": "2026-12-14T05:30:00Z" },
  "experience": [ { "id": 1, "role": "…", "company": "…", "start_date": "2020-03-01",
    "end_date": "", "is_current": true, "highlights": ["…"], "sort_order": 1 } ],
  "education": [ { "id": 1, "institution": "…", "degree": "MSc", "field_of_study": "…" } ],
  "skills": [ { "id": 3, "name": "Go", "source": "cv", "proficiency": 85 } ],
  "cv_count": 1,
  "completion": { "percent": 80, "items": [ { "key": "headline", "label": "Headline", "done": true } ] }
}
```

`completion` is computed server-side from the real row counts — it is never a
client-side guess. `salary_currency` is upper-cased before validation; empty
strings are stored as `NULL` and read back as `""`.

### Skills

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/candidate/skills` | Your skills → `{ "skills": [...] }` |
| `POST` | `/api/v1/candidate/skills` | Add a skill (`name`, optional `proficiency` 0–100) → `201` |
| `PUT` | `/api/v1/candidate/skills/{id}` | Set `proficiency` → `200` |
| `DELETE` | `/api/v1/candidate/skills/{id}` | Remove it → `204` |

Skills live in a global `skills` taxonomy keyed by `slug = lower(name)`, so
re-adding a skill (manually or from a CV) is idempotent and keeps the existing
proficiency (`ON CONFLICT … proficiency = COALESCE(candidate_skills.proficiency, EXCLUDED.proficiency)`).
`source` is `manual` or `cv`.

### Curriculum vitae

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/candidate/cvs` | Your uploads (no extracted text) → `{ "cvs": [...] }` |
| `POST` | `/api/v1/candidate/cvs` | `multipart/form-data` field `file` → `201 { cv, extracted_skills }` |
| `GET` | `/api/v1/candidate/cvs/{id}` | One CV **including** `extracted_text` |
| `GET` | `/api/v1/candidate/cvs/{id}/download` | Original file, `Content-Disposition: attachment` |
| `DELETE` | `/api/v1/candidate/cvs/{id}` | Remove the row and the file → `204` |

Uploads accept **PDF and DOCX only** (checked by magic bytes, not the claimed
type), up to **5 MiB**. The stored name is a generated UUID; the original name
is kept only for display and the download header. Extraction runs
synchronously during the upload: text is stored on the `cvs` row and the
pluggable `SkillExtractor` returns recognised skills, which are attached to the
candidate (existing proficiency is preserved). Failures are recorded on the row
(`extraction_status: failed`, `extraction_error`) instead of failing the upload.

### Job board (candidates)

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/candidate/jobs` | Open listings → `{ jobs, total, limit, offset }` |
| `GET` | `/api/v1/candidate/jobs/{id}` | One listing + `has_applied` + `match_score` |
| `POST` | `/api/v1/candidate/jobs/{id}/apply` | `{ cv_id?, cover_note }` → `201 { application }` |
| `GET` | `/api/v1/candidate/applications` | Your applications, optional `?status=` |
| `GET` | `/api/v1/candidate/dashboard` | `completion`, `counts`, `recent_applications`, `recommended_jobs` |

Search parameters on `GET /api/v1/candidate/jobs`:

| Param | Meaning |
| --- | --- |
| `query` | Keyword over title, company, description and requirements |
| `location` | Location substring |
| `work_mode` | `Remote` \| `Hybrid` \| `On-site` |
| `employment_type` | `Full-time` \| `Part-time` \| `Contract` \| `Internship` |
| `experience` | `Junior` \| `Mid` \| `Senior` \| `Lead` |
| `skills` | Comma-separated skill names (AND semantics) |
| `limit` / `offset` | Paging (default 20, max 100) |

`match_score` is the real overlap between the candidate's skills and the
listing's required skills, in percent — `null` when the listing names no
skills. Applying twice → `409 already_applied`; applying to a closed listing →
`409 job_closed`; another candidate's `cv_id` → `404`.

### Recruiter jobs & pipeline

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/recruiter/jobs` | Your listings, optional `?status=` |
| `POST` | `/api/v1/recruiter/jobs` | Create a **draft** listing → `201` |
| `GET` | `/api/v1/recruiter/jobs/{id}` | One of your listings |
| `PUT` | `/api/v1/recruiter/jobs/{id}` | Replace the listing → `200` |
| `POST` | `/api/v1/recruiter/jobs/{id}/publish` | `draft`/`closed` → `open`, stamps `published_at` |
| `POST` | `/api/v1/recruiter/jobs/{id}/close` | `open` → `closed` (stays visible to you) |
| `GET` | `/api/v1/recruiter/jobs/{id}/applications` | Applications for one listing |
| `GET` | `/api/v1/recruiter/applications` | All your applications, `?status=&job_id=&query=&limit=` |
| `PATCH` | `/api/v1/recruiter/applications/{id}` | `{ status }` → `200` + activity event |
| `GET` | `/api/v1/recruiter/candidates` | Talent pool, `?query=` over name/email/title/skill |
| `GET` | `/api/v1/recruiter/pipeline` | `{ stages: [{stage,count,conversion}], total }` |
| `GET` | `/api/v1/recruiter/dashboard` | `counts`, `stages`, `recent_applicants`, `recent_activity`, `latest_jobs` |

Job input: `company`, `title`, `description`, `requirements[]`, `location`,
`work_mode`, `employment_type`, `experience_level`, `salary_min/max/currency`,
`skills[]`. Unknown enum values are a `400 validation_failed` with per-field
messages. **Ownership is part of every query**: a listing or application that
belongs to someone else is `404 not_found`, and the opposite role is `403`.

Stage transitions are append-only in `application_events`, so `recent_activity`
and the stage conversions are computed from real history; re-sending the same
status is a no-op and writes no event.

### Errors

```json
{ "error": { "code": "email_taken", "message": "an account with this email address already exists", "request_id": "6617ef4b1c8df7a8" } }
```

| Code | Status | Meaning |
| --- | --- | --- |
| `validation_failed` | 400 | Field errors, with a `details` map of per-field messages |
| `invalid_json` | 400 | Malformed or oversized body, or unknown fields |
| `invalid_credentials` | 401 | Wrong email **or** password (identical for both, no enumeration) |
| `unauthorized` | 401 | No valid session |
| `token_expired` | 401 | Access token expired — the client may refresh and retry |
| `session_expired` | 401 | Refresh token missing, expired or revoked |
| `email_taken` | 409 | Email already registered (case-insensitive) |
| `already_applied` | 409 | The candidate already applied to this listing |
| `duplicate_file` | 409 | Identical CV bytes are already on file for this account |
| `job_closed` | 409 | The listing is no longer accepting applications |
| `unsupported_type` | 415 | Upload is not a PDF or DOCX (magic-byte check) |
| `file_too_large` | 413 | Upload exceeds the 5 MiB document limit |
| `invalid_upload` | 400 | Multipart body missing/unreadable, or no text could be extracted |
| `too_many_skills` | 409 | More skills than one document may contribute |
| `forbidden` | 403 | Signed in, but the role cannot access this resource |
| `csrf_failed` | 403 | Missing or disallowed `Origin` on a state-changing request |
| `not_found` / `method_not_allowed` | 404 / 405 | Routing errors |
| `internal_error` | 500 | Unexpected server failure — details go to the logs only |

Every response carries an `X-Request-ID` header that is echoed back and written to the
structured logs.

AI service endpoints: `GET /health`, `GET /api/v1/health`, interactive docs at `/docs`.

## Database & migrations

- Naming follows the `<version>_<name>.up.sql` / `.down.sql` convention.
- **Applied automatically at startup** when `AUTO_MIGRATE=true`. The runner:
  - applies files in ascending order, each inside its **own transaction**, so a failure
    rolls back cleanly;
  - records `version` + a **SHA-256 checksum** in `schema_migrations`, and **refuses to
    start** if an already-applied file was edited afterwards.
- `make migrate` applies the same files manually through `psql` (idempotent).
- `0001_create_users` (unchanged from Phase 1):
  - `role` constrained to `candidate` or `recruiter`
  - `password_hash` + `password_algo` — **hashes only, never plaintext**
  - case-insensitive email uniqueness (`users_email_lower_unique`), role/created-at indexes,
    `updated_at` trigger
- `0002_create_sessions`:
  - `id` (random 128-bit session id), `user_id` → `users(id) ON DELETE CASCADE`
  - `refresh_token_hash` — SHA-256 of the refresh token, **never the token itself**
  - `expires_at`, `created_at`, `user_agent`, indexes on `user_id` and `expires_at`

Phase 3 domain schema (auth tables untouched):

| Migration | Tables | Notes |
| --- | --- | --- |
| `0003_candidate_profiles` | `candidate_profiles` | one row per candidate; salary-range and work-mode checks; `updated_at` trigger |
| `0004_profile_experience` | `profile_experience` | date order + `is_current ⇒ end_date IS NULL` checks |
| `0005_profile_education` | `profile_education` | date order check, `sort_order` |
| `0006_skills` | `skills`, `candidate_skills` | global taxonomy (`slug` unique) + per-candidate assignment with `source` and 0–100 `proficiency` |
| `0007_cvs` | `cvs` | `user_id`, `stored_path`, `checksum_sha256` (**unique per user** → duplicate detection), extraction fields |
| `0008_jobs` | `jobs`, `job_skills` | ownership (`owner_user_id`), enum checks, `published_at` only once published, six board indexes |
| `0009_applications` | `applications` | `UNIQUE (job_id, candidate_id)` is the duplicate-apply guard; `cv_id … ON DELETE SET NULL` |
| `0010_application_events` | `application_events` | append-only history behind the activity feed and stage conversions |
| `0011_widen_cv_mime_type` | — | widens `cvs.mime_type` for full-length DOCX types |

- Every domain table carries `created_at`/`updated_at` (trigger-maintained where
  mutated), foreign keys with explicit `ON DELETE` behaviour and the indexes its
  queries actually use.
- Roll back with the matching `.down.sql` (manual, destructive). The whole Phase 3
  set was verified reversible: after running every `.down.sql` the domain tables
  are gone and `0001`/`0002` remain intact.

### Schema at a glance

```
users                                   sessions
────                                    ────────
id            BIGSERIAL PK              id              TEXT PK
role          VARCHAR CHECK (…)          user_id         BIGINT → users.id CASCADE
full_name     VARCHAR(120)               refresh_token_hash TEXT (SHA-256)
email         VARCHAR(320)               expires_at      TIMESTAMPTZ
password_hash VARCHAR(255)  Argon2id     created_at      TIMESTAMPTZ DEFAULT now()
password_algo VARCHAR(32)                user_agent      TEXT
email_verified BOOLEAN
is_active     BOOLEAN
last_login_at TIMESTAMPTZ
created_at / updated_at
```

```
candidate_profiles          profile_experience / profile_education
─────────────────           ───────────────────────────────────────
user_id      PK → users     id, user_id → users (CASCADE), sort_order
headline     VARCHAR(140)    role/company/institution/degree  NOT NULL
summary      TEXT            start_date DATE, end_date DATE (nullable)
location     TEXT            is_current, highlights TEXT[]
open_to_work BOOLEAN         CHECK (end_date IS NULL OR end_date >= start_date)
desired_roles TEXT[]         updated_at trigger
work_mode / notice_period / salary_min / salary_max / salary_currency

skills / candidate_skills   cvs
──────────────────────      ───
name, slug UNIQUE           id, user_id → users
proficiency 0–100 NULL       original_name, stored_path (UUID), mime_type
source manual|cv             checksum_sha256 UNIQUE (user_id, checksum)
                             extraction_status, extraction_error, extracted_text

jobs / job_skills           applications / application_events
───────────────             ──────────────────────────────────
owner_user_id → users       job_id → jobs, candidate_id → users
company/title/description   cv_id → cvs ON DELETE SET NULL
work_mode/employment_type/  status ∈ applied|screening|interview|offer|rejected
  experience_level CHECKs   UNIQUE (job_id, candidate_id)
status draft|open|closed    kind ∈ applied|status_changed
published_at (once live)    from_status NULL-able, to_status NOT NULL
```

## Commands cheat sheet

```bash
# Backend
make fmt          # gofmt -w ./backend
make vet          # go vet ./...
make test         # go test ./...
make build        # go build -o backend/bin/talentorbit-api ./backend/cmd/server
make check        # fmt + vet + test + build
make api          # run the API (reads .env automatically)

# Frontend
make frontend               # dev server
make frontend-build         # type-check + production bundle
make typecheck              # tsc only
make smoke                  # SSR-render every route as a regression check

# AI service
make ai
cd ai-service && .venv/bin/python -m pytest -q

# Database
make migrate                # psql against DATABASE_URL (no Docker)
make migrate-docker         # through docker compose
make db-up / db-down

# Live end-to-end (API must be running; see scripts/ for details)
./scripts/e2e_api.sh        # 76 curl checks against real PostgreSQL
node scripts/e2e_browser.mjs # 19 headless-Chrome checks through the real UI
```

## Tests & verification

| Area | Command | Result |
| --- | --- | --- |
| Go — auth primitives (Argon2id, JWT, cookies) | `go test ./backend/internal/auth/` | ✅ 16 tests pass |
| Go — CV file storage (paths, magic bytes, limits) | `go test ./backend/internal/cvfiles/` | ✅ 6 tests pass |
| Go — text extraction (PDF, DOCX, edge cases) | `go test ./backend/internal/extract/` | ✅ 19 tests pass |
| Go — HTTP layer (auth flow, profile, skills, CV, jobs, applications, ownership, CSRF, CORS) | `go test ./backend/internal/server/` | ✅ **77 tests** pass |
| Go static analysis | `go vet ./...` | ✅ clean |
| Go formatting | `gofmt -l ./backend` | ✅ no files listed |
| Frontend type-check | `npm run typecheck` | ✅ clean |
| Frontend production build | `npm run build` (tsc + vite) | ✅ pass |
| Frontend route + guard smoke test | `npm run smoke` | ✅ 15 checks pass |
| Python tests (health, root, 404, config) | `ai-service/.venv/bin/python -m pytest -q` | ✅ 5 passed |
| **Live API end-to-end (real PostgreSQL)** | `./scripts/e2e_api.sh` | ✅ **76 checks** pass |
| **Real-browser end-to-end (headless Chrome)** | `node scripts/e2e_browser.mjs` | ✅ **19 checks** pass |

**118 Go test cases** in total. The Go HTTP tests run against **in-memory
`AuthStore` and `DomainStore` doubles**, so the real handlers, middleware,
cookies, JWTs, validation and routing are exercised without a database; the SQL
layer itself is verified by the two live suites, which cover role permissions
(recruiter/candidate cross-access → `403`), data ownership (foreign ids → `404`),
duplicate guards, upload validation, search filters and status transitions.

The live suites expect a running, migrated API:

```bash
make api                                    # terminal 1
psql "$DATABASE_URL" -c "TRUNCATE users, sessions, jobs, applications, cvs,
  skills, candidate_skills, job_skills, profile_experience, profile_education,
  candidate_profiles, application_events CASCADE;"   # clean board for count assertions
./scripts/e2e_api.sh                        # terminal 2
make frontend                               # terminal 3 (dev server on :5173)
node scripts/e2e_browser.mjs
```

## Security notes

- No secrets in the repository: `.env` is git-ignored (mode `600`), `.env.example` contains
  placeholders only. Real environment variables always override `.env`.
- **Argon2id** (m=64 MiB, t=3, p=4, 16-byte salt, 32-byte key) with per-password random
  salts; stored as standard PHC strings. Plaintext is never stored or logged, and the hash
  has no field in any API response type.
- **Constant-time** password comparison; unknown email and wrong password return the *same*
  `401 invalid_credentials`, so responses cannot be used to enumerate accounts.
- Access tokens are short-lived (15 min) and are **re-checked against the `sessions` table**
  on every request — logout is immediate, not "eventually".
- Only the SHA-256 of the refresh token is persisted; a database leak cannot be replayed as
  a live session. Refresh-token reuse revokes the session outright.
- Session cookies are `HttpOnly` (invisible to `document.cookie`) and follow the configured
  cookie policy: `SameSite=None; Secure` when `APP_ENV=production` (or `COOKIE_SECURE=true`),
  `SameSite=Lax` otherwise — so a separately hosted frontend can authenticate its `fetch`
  calls while local development keeps the stricter attribute.
- CSRF: a required, allow-listed `Origin` on every state-changing request — the primary
  defence in production, where cookies must be `SameSite=None`. CORS echoes the exact origin
  and never uses `*` alongside credentials.
- Request bodies are size-limited (1 MiB) and unknown JSON fields are rejected.
- Passwords must be at least 8 characters with a letter and a digit (policy shared by the
  frontend validation messages and the backend).
- `JWT_SECRET` must be at least 32 characters or the API refuses to start.

## Roadmap

**Phase 3 (done):** candidate profiles with completion tracking · CV upload (PDF/DOCX,
magic-byte validated, 5 MiB, UUID-named files) with text and skill extraction · recruiter job
listings (create/edit/publish/close) · keyword + filter job search with skill-overlap scoring ·
applications with duplicate and closed-job guards · pipeline, talent pool and both dashboards ·
reversible migrations `0003`–`0011`.

**Next:** AI-assisted parsing and ranking (swap the dictionary `SkillExtractor` for a model) ·
recruitment analytics · workflow automation · email notifications.

---

*Phase 3 — profiles, CVs, jobs and applications · MIT-ready structure · built with React, Go,
FastAPI and PostgreSQL.*

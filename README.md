# Voting System (Golang)

Simple learning project to build a voting system using:
- Go
- Gin (HTTP framework)
- GORM
- MySQL

This project is designed for first-time backend learning: CRUD data, voting flow, transaction safety, and integration testing.

## Features

- Create and list candidates
- Delete candidate
- Create and list voters
- Vote endpoint with one-voter-one-vote rule
- Ranking endpoint sorted by total votes
- Simple web demo page for manual testing (`/`)
- MySQL integration tests
- Optional JWT admin auth for protected candidate management endpoints

## Project Structure (Layered Architecture)

```text
voting-system/
  config/          # environment-based configuration
  database/        # DB connection + migration + pool
  models/          # GORM entities
  repository/      # data access layer
  service/         # business rules
  controllers/     # HTTP handlers (thin)
  middleware/      # logger, rate limit, auth, error mapping
  errorspkg/       # domain errors
  token/           # JWT issue/parse (used by auth service + middleware)
  routes/          # route wiring + middleware stack
  web/             # demo UI
  postman/         # Postman collection for API testing
  scripts/         # helper scripts (run-local.ps1)
  docs/uml/        # component, class, sequence and state diagrams
  main.go
```

### Why this structure

- **Repository**: only talks to database.
- **Service**: contains business rules (one vote per voter, validation).
- **Controller**: translates HTTP request/response only.
- **Middleware**: cross-cutting concerns (logging, rate limit, auth).
- **errorspkg**: consistent API error format.

The UML views live in [`docs/uml/`](docs/uml/README.md): component, class,
sequence for casting a vote, and the voter state machine.

## Unified API Response Schema

Every JSON endpoint uses one envelope so frontend and Postman stay consistent.

**Success**

```json
{
  "data": {},
  "meta": {
    "message": "candidates retrieved",
    "count": 2,
    "request_id": "uuid"
  }
}
```

- `data` holds the payload (object, array, or `null`).
- `meta.message` is a short human-readable status.
- `meta.count` is present for list endpoints.
- `meta.request_id` matches the request logger ID when available.

**Error**

```json
{
  "code": "UNAUTHORIZED",
  "message": "authentication required"
}
```

Common codes: `INVALID_INPUT`, `NOT_FOUND`, `ALREADY_VOTED`, `ALREADY_EXISTS`, `UNAUTHORIZED`, `FORBIDDEN`, `RATE_LIMITED`, `NOT_READY`, `INTERNAL_SERVER_ERROR`.

## Role-Based API Policy

Routes are grouped by responsibility under `/api/v1`:

| Group | Path prefix | Who | Allowed actions |
|-------|-------------|-----|-----------------|
| **Public** | `/api/v1/public` | Anyone | List candidates, ranking, list voters, register voter, cast vote |
| **Admin** | `/api/v1/admin` | Admin JWT | Create/delete candidates, register admin, change own password |
| **Auth** | `/api/v1/auth` | Anyone | Login, refresh tokens |

Rules enforced:
- **Admin**: `POST/DELETE /api/v1/admin/candidates`, `POST /api/v1/admin/admins`, `PUT /api/v1/admin/password`
- **Voter**: one vote per voter (enforced in service/DB transaction on `POST /api/v1/public/vote`)
- **Public**: read-only candidate data + voter registration without token

Legacy routes (without `/public` or `/admin`) remain for the demo web UI.

## API Endpoints

Versioned routes are available under `/api/v1/*`.
Legacy routes (without prefix) are still supported for compatibility.

- `GET /` -> demo page
- `GET /api/v1/public/candidates`
- `GET /api/v1/public/candidates/ranking`
- `POST /api/v1/public/vote`
- `POST /api/v1/admin/candidates` (admin)
- `DELETE /api/v1/admin/candidates/:id` (admin)
- `POST /api/v1/admin/admins` (admin — register new admin)
- `PUT /api/v1/admin/password` (admin — change own password)
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /healthz` (app process health)
- `GET /readyz` (app + database readiness)

### Example Payloads

Create candidate:

```json
{
  "name": "Alice",
  "country": "Indonesia"
}
```

Create voter:

```json
{
  "name": "Budi",
  "email": "budi@example.com"
}
```

Vote:

```json
{
  "voter_id": 1,
  "candidate_id": 1
}
```

Admin login (when `AUTH_ENABLED=true`):

```json
{
  "email": "admin@voting.local",
  "password": "admin123"
}
```

Use returned `access_token` for protected endpoints:

`Authorization: Bearer <token>`

Protected when auth is enabled:
- `POST /api/v1/admin/candidates` (or legacy `POST /candidates`)
- `DELETE /api/v1/admin/candidates/:id` (or legacy `DELETE /candidates/:id`)
- `POST /api/v1/admin/admins`
- `PUT /api/v1/admin/password`

Register new admin (admin token required):

```json
{
  "name": "Ops Admin",
  "email": "ops@voting.local",
  "password": "securepass123"
}
```

Change password (admin token required):

```json
{
  "current_password": "admin123",
  "new_password": "newsecurepass123"
}
```

## Prerequisites

- Go 1.23+
- MySQL running locally
- Database created (example: `dbvoting`)

## Run Locally

1. Set environment variable:

Windows PowerShell:

```powershell
$env:DB_DSN="root:@tcp(127.0.0.1:3306)/dbvoting?charset=utf8mb4&parseTime=True&loc=Local"
$env:GIN_MODE="debug"
$env:RATE_LIMIT="100"
$env:RATE_LIMIT_WINDOW_SEC="60"
$env:AUTH_ENABLED="true"
$env:ADMIN_EMAIL="admin@voting.local"
$env:ADMIN_PASSWORD="admin123"
$env:JWT_SECRET="change-me-in-production"
$env:ACCESS_TOKEN_EXPIRY_MINUTES="15"
$env:REFRESH_TOKEN_EXPIRY_HOURS="168"
```

2. Run app (option A — manual):

```powershell
go run .
```

Or option B — helper script (sets common env defaults):

```powershell
.\scripts\run-local.ps1
```

3. Open:

`http://localhost:8080`

4. Check service health:

`http://localhost:8080/healthz`

5. Check service readiness (must include DB ready):

`http://localhost:8080/readyz`

### Web demo workflow (with auth enabled)

1. Open `http://localhost:8080`
2. **Login** as admin (default: `admin@voting.local` / `admin123`)
3. **Create candidate** (uses JWT automatically)
4. **Delete candidate** from the table (admin only)
5. **Create voter** → **Vote** (public, no admin token needed)

## Postman / API testing

Import the collection:

`postman/Voting-System.postman_collection.json`

Steps:

1. Set collection variable `baseUrl` = `http://localhost:8080`
2. Run **Auth → Admin Login** (saves `adminToken` automatically)
3. Run **Candidates → Create Candidate (Admin)** or **Delete Candidate (Admin)**
4. Run **Voters → Create Voter** then **Vote → Cast Vote**

PowerShell quick test (without Postman):

```powershell
# Login
$login = Invoke-RestMethod -Method POST -Uri http://localhost:8080/api/v1/auth/login `
  -ContentType application/json `
  -Body '{"email":"admin@voting.local","password":"admin123"}'

# Create candidate (admin)
Invoke-RestMethod -Method POST -Uri http://localhost:8080/api/v1/admin/candidates `
  -Headers @{ Authorization = "Bearer $($login.data.access_token)" } `
  -ContentType application/json `
  -Body '{"name":"Alice","country":"Indonesia"}'
```

## Containerization (Docker + Compose)

This setup is recommended for scalable local development because app and MySQL run in isolated services.

### 1) Prepare environment file

Copy `.env.example` into `.env`, then adjust values if needed.

Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

### 2) Build and run containers

```powershell
docker compose up --build -d
```

### 3) Verify

- API + demo web: `http://localhost:8080`
- Health endpoint: `http://localhost:8080/healthz`
- Readiness endpoint: `http://localhost:8080/readyz`

### 4) Stop containers

```powershell
docker compose down
```

To also remove MySQL data volume:

```powershell
docker compose down -v
```

## Scalability Notes

- App is stateless, so it can be scaled horizontally (multiple app containers).
- Database uses connection pool settings for more stable traffic handling.
- `/healthz` endpoint is provided for health checks.
- `/readyz` verifies DB connectivity so deployment can detect when app is really ready.
- For real production scale, add:
  - reverse proxy/load balancer (Nginx/Traefik)
  - managed MySQL or replicated database topology
  - external cache/message broker if needed

## Smooth Run Setup (Step-by-Step)

This section is the safest path for first run and troubleshooting.

### Local (without Docker)

1. Start MySQL and make sure DB exists:
   - Database name example: `dbvoting`
2. Set env variable in the same terminal:

```powershell
$env:DB_DSN="root:@tcp(127.0.0.1:3306)/dbvoting?charset=utf8mb4&parseTime=True&loc=Local"
$env:PORT="8080"
```

3. Run:

```powershell
go run .
```

4. Validate in order:
   - `GET /healthz` should return JSON with `data.status` = `ok`
   - `GET /readyz` should return JSON with `data.status` = `ready`
   - open `http://localhost:8080` for web demo

### Docker Compose (recommended)

1. Copy env file:

```powershell
Copy-Item .env.example .env
```

2. Start services:

```powershell
docker compose up --build -d
```

3. Check status:

```powershell
docker compose ps
docker compose logs -f app
```

4. Validate:
   - `http://localhost:8080/healthz`
   - `http://localhost:8080/readyz`
   - `http://localhost:8080`

### Troubleshooting Quick List

- Error `DB_DSN is required`
  - You forgot to set `DB_DSN` in the current terminal.
- `readyz` fails but `healthz` is ok
  - App is alive, but cannot reach MySQL. Check DSN host/port/user/password/database.
- Port `8080` already used
  - Change `PORT` env or stop the process using 8080.
- Docker app restarts repeatedly
  - Run `docker compose logs -f app` and `docker compose logs -f mysql` to inspect startup failures.

## Run Tests

Unit tests (no MySQL) run with:

```powershell
go test ./... -count=1
```

MySQL integration tests are behind the `integration` build tag. Use a separate database, for example `dbvoting_test`.

Windows PowerShell:

```powershell
$env:TEST_DB_DSN="root:@tcp(127.0.0.1:3306)/dbvoting_test?charset=utf8mb4&parseTime=True&loc=Local"
go test -tags=integration ./... -v
```

If `TEST_DB_DSN` is not set, integration tests skip even when the tag is enabled.

## Push This Project to GitHub

From inside `voting-system` directory:

```powershell
git init
git add .
git commit -m "Initial voting system project"
git branch -M main
git remote add origin https://github.com/<your-username>/voting-system.git
git push -u origin main
```

If this folder is already inside another git repository, create a new GitHub repository from that current root and push normally from your current branch.

### Suggested first repository description

`A beginner-friendly Golang voting system with Gin, GORM, MySQL, integration tests, and Docker Compose setup.`

## Learning Notes

- `POST /vote` uses a database transaction and row locking to reduce race conditions.
- A voter can vote only once (`voted = true` after success).
- Candidate votes are incremented atomically in SQL.

---

Made for learning backend fundamentals in Golang.
TBH I'm still vibecoding all of these code. However, I will plan to learn little by little to improve my golang skills and I'm so happy if anyone could give me any feedback, harsh or kind accepted :)

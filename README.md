# Wishlist API

A production-grade REST API for managing wishlists and gifts, written in Go 1.21+
with PostgreSQL and Docker Compose.

Users register, create wishlists, add gift items, and share a unique public link.
Anyone who has the link can view the wishlist and **reserve** an item exactly once,
without authentication — perfect for "secret Santa" style coordination.

## Features

- JWT-based auth (register/login), bcrypt-hashed passwords
- CRUD for wishlists (title, description, event date) scoped to the owner
- CRUD for gift items (title, description, product URL, priority 1–5)
- Public read endpoint by token
- Public reservation endpoint — race-safe via `SELECT … FOR UPDATE`, rejects double-booking
- Input validation, strict JSON bodies, clean error responses
- Embedded database migrations applied at startup
- OpenAPI 3 spec served at `/openapi.yaml` + Swagger UI at `/docs`
- Graceful shutdown on SIGINT/SIGTERM with connection draining
- Minimal vanilla-JS frontend at `/` (no build step)
- Unit tests for the full business logic (incl. concurrent-booking scenario)

## Design choices worth calling out

- **Owner does not see booking status.** When the owner opens their wishlist they see
  the item list with no reservation info. This is the classic wishlist UX — it preserves
  the surprise. Visitors using the public token see reservation state.
- **Ownership is silent.** Accessing a wishlist that does not belong to you returns
  `404 Not Found`, not `403 Forbidden`, so the API never leaks the existence of
  another user's resource.
- **Capabilities-by-token.** Public access is granted by a 256-bit random token
  (base64url). Knowing the token *is* the capability; no auth needed.
- **Race-safe booking.** `Reserve` opens a transaction, locks the item row with
  `SELECT … FOR UPDATE`, rejects if already reserved, otherwise marks it and commits.
- **Migrations run in-process** via `golang-migrate` with embedded SQL files. One command,
  one container — no sidecar, no manual step.
- **All config via env vars** — see [.env.example](.env.example).

## Run

```bash
docker-compose up --build
```

That's it. The API will be live on <http://localhost:8080>.
- Frontend: <http://localhost:8080/>
- Swagger UI: <http://localhost:8080/docs>
- Health: <http://localhost:8080/health>

To run the test suite locally:

```bash
go test ./...
```

## Configuration

Copy `.env.example` to `.env` (optional — defaults work for docker-compose) and
edit as needed. Important values:

| Variable | Purpose |
|----------|---------|
| `HTTP_PORT` | Port the API listens on (default `8080`) |
| `POSTGRES_*` | Database connection parameters |
| `JWT_SECRET` | Signing key for access tokens (≥ 16 chars, change in prod!) |
| `JWT_TTL` | Access token lifetime (default `24h`) |
| `PUBLIC_BASE_URL` | Used to build shareable links returned by the API |
| `HTTP_SHUTDOWN_TIMEOUT` | Graceful shutdown drain time |

## API quick reference

All JSON, all UTF-8. Authenticated endpoints expect `Authorization: Bearer <token>`.

### Auth

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"supersecret"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"supersecret"}'
# → { "token": "eyJ...", "expires_at": "...", "user": {...} }
```

### Wishlists (authenticated)

```bash
TOKEN=eyJ...

# Create
curl -X POST http://localhost:8080/api/v1/wishlists \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Birthday","description":"My 30th","event_date":"2030-05-17"}'

# List
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/wishlists

# Get one (with items)
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/wishlists/$ID

# Update
curl -X PUT http://localhost:8080/api/v1/wishlists/$ID \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Birthday party","description":"updated","event_date":"2030-05-17"}'

# Delete
curl -X DELETE http://localhost:8080/api/v1/wishlists/$ID \
  -H "Authorization: Bearer $TOKEN"
```

### Items (authenticated, scoped to a wishlist)

```bash
# Create item
curl -X POST http://localhost:8080/api/v1/wishlists/$ID/items \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Book","description":"Sapiens","product_url":"https://example.com/book","priority":4}'

# Update item
curl -X PUT http://localhost:8080/api/v1/wishlists/$ID/items/$ITEM_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Book (hardcover)","description":"","product_url":"","priority":5}'

# Delete item
curl -X DELETE http://localhost:8080/api/v1/wishlists/$ID/items/$ITEM_ID \
  -H "Authorization: Bearer $TOKEN"
```

### Public endpoints (no auth)

```bash
# Read the wishlist by its shareable token
curl http://localhost:8080/api/v1/public/wishlists/$PUBLIC_TOKEN

# Reserve an item (fails with 409 if already reserved)
curl -X POST http://localhost:8080/api/v1/public/wishlists/$PUBLIC_TOKEN/items/$ITEM_ID/reserve
```

## Error format

```json
{ "error": "validation failed", "details": { "email": "must be a valid email" } }
```

| HTTP | Meaning |
|------|---------|
| 400  | Invalid JSON or validation error |
| 401  | Missing/invalid/expired token, or wrong credentials |
| 404  | Resource not found (or not yours) |
| 409  | Email already taken, or item already reserved |
| 500  | Unexpected server error |

## Project layout

```
cmd/api/               # entrypoint: config, migrations, graceful shutdown
internal/config/       # env var loading + validation
internal/domain/       # core models and sentinel errors
internal/repository/   # PostgreSQL access (pgx) + embedded migrations
internal/service/      # business logic (fully unit-tested)
internal/handler/      # HTTP handlers, DTOs, router
internal/httpx/        # JSON, validation, auth middleware
internal/token/        # JWT issue/parse
internal/web/          # embedded SPA (HTML/CSS/JS)
internal/apidocs/      # embedded openapi.yaml
```

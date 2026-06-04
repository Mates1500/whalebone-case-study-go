# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project context

Whalebone case-study task. A small Go microservice exposing two JSON endpoints backed by Postgres:

- `POST /save` - persist a user (`external_id`, `name`, `email`, `date_of_birth`). `external_id` is **client-supplied**: a missing or nil UUID is rejected with `400`, and a malformed one is rejected by JSON binding.
- `GET /:id` - fetch a stored user by `external_id`.

Module path: `whalebone-case-study/api-server`. Go toolchain pinned to `1.26.4`.

The bonus integration test (program-as-a-whole, real env, real DB, HTTP client) is implemented in `integration_test.go`: it drives the running compose stack over HTTP rather than orchestrating its own containers.

## Layout

```
/
  main.go              wire-up: load config, open DB, register routes
  config.go            env parsing (DATABASE_URL, HTTP_ADDR)
  db.go                GORM open + retry loop + AutoMigrate
  integration_test.go  full-stack test over HTTP (build tag `integration`)
  internal/user/
    user.go            User model (UUID is the primary key)
    repository.go      Repository + NewRepository
    controller.go      repository interface + Controller + NewController + RegisterRoutes + Save/Get
    controller_test.go unit tests against an in-memory fake repo (httptest)
    dto.go             SaveRequest, Response
  Dockerfile           multi-stage: golang:1.26-alpine → alpine:3.20
  docker-compose.yml   postgres:16-alpine + api, healthcheck-gated
  .env.example         template; copied to .env (gitignored) before running
  README.md            bootstrap-level run instructions
```

Stack: Gin (HTTP), GORM + `gorm.io/driver/postgres`, `google/uuid`.

## Commands

```powershell
docker compose up --build      # canonical way to run (see README)
docker compose down -v         # stop and wipe the Postgres volume

go build ./...                 # compile check (no run)
go run .                       # run on host; requires Postgres + env vars set externally
go mod tidy

go test ./...                  # unit tests (in-memory fake repo; no Docker)
go test -tags=integration ./...  # full-stack test; needs the compose stack already up
```

## Code style

### 1. Think Before Coding

**Don't assume. Don't hide confusion. Surface tradeoffs.**

Before implementing:
- State your assumptions explicitly. If uncertain, ask.
- If multiple interpretations exist, present them - don't pick silently.
- If a simpler approach exists, say so. Push back when warranted.
- If something is unclear, stop. Name what's confusing. Ask.

### 2. Simplicity First

**Minimum code that solves the problem. Nothing speculative.**

- No features beyond what was asked.
- No abstractions for single-use code.
- No "flexibility" or "configurability" that wasn't requested.
- No error handling for impossible scenarios.
- If you write 200 lines and it could be 50, rewrite it.

Ask yourself: "Would a senior engineer say this is overcomplicated?" If yes, simplify.

### 3. Surgical Changes

**Touch only what you must. Clean up only your own mess.**

When editing existing code:
- Don't "improve" adjacent code, comments, or formatting.
- Don't refactor things that aren't broken.
- Match existing style, even if you'd do it differently.
- If you notice unrelated dead code, mention it - don't delete it.

When your changes create orphans:
- Remove imports/variables/functions that YOUR changes made unused.
- Don't remove pre-existing dead code unless asked.

The test: Every changed line should trace directly to the user's request.

### 4. Goal-Driven Execution

**Define success criteria. Loop until verified.**

Transform tasks into verifiable goals:
- "Add validation" → "Write tests for invalid inputs, then make them pass"
- "Fix the bug" → "Write a test that reproduces it, then make it pass"
- "Refactor X" → "Ensure tests pass before and after"

For multi-step tasks, state a brief plan:
```
1. [Step] → verify: [check]
2. [Step] → verify: [check]
3. [Step] → verify: [check]
```

Strong success criteria let you loop independently. Weak criteria ("make it work") require constant clarification.

## Architectural decisions

- **Client-supplied `external_id`.** Per the spec, `external_id` comes in the POST body and is the UUID the record is stored under. A nil/missing value returns `400`; a malformed string is caught by JSON binding. Because it is also the primary key, re-POSTing the same UUID collides on insert (currently surfaces as `500`).
- **UUID is the primary key.** No internal numeric PK. Postgres handles UUID PKs natively; for this entity-count and workload there's no reason to add a second identifier column.
- **Request / response DTOs are split from the model.** `SaveRequest` carries Gin `binding` tags; `Response` carries the spec's exact JSON shape; the GORM model (`User`) carries only `gorm` tags. No tag stacking on a single struct.
- **`DateOfBirth` is `*time.Time` in `SaveRequest`** so `binding:"required"` catches missing/zero values. On `User` and `Response` it's a value `time.Time`.
- **Config is fully env-driven.** `DATABASE_URL` is required (no default - fail fast). `HTTP_ADDR` defaults to `:8080`. `.env` → compose → container env → `LoadConfig`.
- **DB connection retries on startup** (`db.go`, 10×1s) to bridge the gap between compose's `service_healthy` and Postgres actually accepting the first query.
- **`AutoMigrate` runs at startup.** No separate migration tool. Acceptable for a one-entity MVP; revisit if the schema grows.
- **Constructors (`NewRepository`, `NewController`) exist specifically because `internal/user` is a separate package** with private fields. They are not boilerplate to be removed - the package boundary makes them load-bearing.
- **Error wrapping uses the Go idiom**: `fmt.Errorf("verb-phrase: %w", err)`. No `"failed to ..."` prefixes; the chain composition reads cleaner at the log site.
- **Routes live on `Controller.RegisterRoutes`, not inline in `main`.** It is the single source of truth for the endpoint table, called by both `main` and the controller test, so adding an endpoint touches one place.
- **`Controller` depends on a `repository` interface, not `*Repository`.** The unexported, consumer-side interface (declared in `controller.go`) exists solely so unit tests can supply an in-memory fake; the real `*Repository` satisfies it implicitly.
- **Integration test reuses the compose stack instead of testcontainers.** `integration_test.go` (build tag `integration`) hits the already-running `api` container over HTTP - no extra Go dependency, and it exercises the real built image. It skips (not fails) if the stack isn't reachable.

# Whalebone Case Study - User Microservice

Small Go HTTP service that persists users in Postgres, runnable end-to-end via Docker Compose.

## Prerequisites

- Docker (with Compose v2) - to build and run the service
- Go - to run the tests on the host

## Setup

```bash
cp .env.example .env
```

Adjust values in `.env` if needed; the defaults are fine for local use.

## Run

```bash
docker compose up --build
```

Stop and wipe the Postgres volume:

```bash
docker compose down -v
```

## Test

```powershell
go test ./...                     # unit tests, no Docker
docker compose up --build -d      # integration test needs the stack running
go test -tags=integration ./...
docker compose down -v
```

## Notes

I used Claude Code as an assistant to help translate my ideas into Go, a language I'm still learning. I directed the design decisions throughout and scrutinized the choices along the way.

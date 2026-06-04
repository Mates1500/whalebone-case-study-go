# Whalebone Case Study - User Microservice

Small Go HTTP service that persists users in Postgres, runnable end-to-end via Docker Compose.

## Prerequisites

- Docker (with Compose v2)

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

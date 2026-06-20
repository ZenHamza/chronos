# Chronos — Distributed Task Scheduler

Cron-like task scheduler with REST API, webhook support, and Redis-backed persistent storage.

## Features

- Cron expressions and `@every` intervals
- REST API for job management
- Docker deployment with docker-compose
- Slack/Discord webhook integration ready
- Persistent job store via Redis
- Structured logging with zerolog

## Tech Stack

- **Go 1.22** — core runtime
- **chi router** — HTTP routing
- **Redis** — job persistence and coordination
- **robfig/cron** — cron expression engine

## Quick Start

```bash
docker compose up -d
```

## API Documentation

| Method | Endpoint            | Description     |
|--------|---------------------|-----------------|
| GET    | `/health`           | Health check    |
| GET    | `/api/jobs`         | List all jobs   |
| POST   | `/api/jobs`         | Create a new job |
| DELETE | `/api/jobs/{name}`  | Delete a job    |

### Example

```bash
curl -X POST localhost:8080/api/jobs \
  -H 'Content-Type: application/json' \
  -d '{"name":"ping","schedule":"@every 10s","command":"ping"}'
```

## Configuration

Set via environment variables (see `.env.example`):

- `REDIS_ADDR` — Redis address (default: `localhost:6379`)
- `PORT` — HTTP server port (default: `8080`)

## License

MIT

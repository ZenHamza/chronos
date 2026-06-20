<div align="center">
  <br/>
  <h1>Chronos</h1>
  <p><strong>Distributed Task Scheduler</strong></p>
  <p>Go 1.22 · chi router · Redis · cron expressions · Docker</p>
  <br/>

  [![CI](https://github.com/ZenHamza/chronos/actions/workflows/ci.yml/badge.svg)](https://github.com/ZenHamza/chronos/actions)
  [![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://go.dev)
  [![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

  <br/>
</div>

## Overview

**Chronos** is a lightweight, distributed task scheduler built in Go. Define jobs using standard cron expressions, manage them via a clean REST API, and persist state in Redis. Designed for microservices that need reliable scheduling without the overhead of Kubernetes CronJobs or external services.

## Features

- **Cron Expressions** — Full `robfig/cron` v3 support with seconds granularity
- **REST API** — Create, list, and delete jobs at runtime
- **Redis-Backed** — Job definitions persisted in Redis, survives restarts
- **Dockerized** — Single `docker compose up` to start scheduler + Redis
- **Structured Logging** — Zero-allocation `zerolog` with colorful console output
- **Graceful Shutdown** — Signal handling (SIGINT/SIGTERM) for clean teardown
- **Extensible** — Register Go functions as job handlers; webhook integration ready

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.22 |
| HTTP Router | `chi/v5` |
| Scheduler | `robfig/cron/v3` |
| Cache | Redis 7 via `go-redis/v9` |
| Logging | `rs/zerolog` |
| Container | Docker + Docker Compose |

## Quick Start

```bash
git clone https://github.com/ZenHamza/chronos.git
cd chronos
docker compose up -d
```

### Verify it's running

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

The scheduler starts with an example job that pings every 30 seconds.

## API Reference

### Health Check

```
GET /health
```

Response: `{"status":"ok"}`

### List Jobs

```
GET /api/jobs
```

Response:
```json
[
  {
    "id": "uuid",
    "name": "example-ping",
    "schedule": "@every 30s",
    "enabled": true,
    "created": "2024-01-15T10:00:00Z"
  }
]
```

### Create Job

```
POST /api/jobs
Content-Type: application/json

{
  "name": "my-job",
  "schedule": "*/5 * * * *",
  "command": "custom-handler"
}
```

Response (201):
```json
{"id": "uuid", "name": "my-job"}
```

### Delete Job

```
DELETE /api/jobs/{name}
```

Response: 204 No Content

## Architecture

```
┌──────────┐     HTTP      ┌──────────┐     ┌───────┐
│  Client  │ ─────────────→ │ Chronos  │────→│ Redis │
│ (curl/UI)│ ←──────────── │ (Go)    │←────│       │
└──────────┘               └──────────┘     └───────┘
                               │
                               │ cron engine
                               ▼
                         ┌──────────┐
                         │  Job fn  │
                         └──────────┘
```

The scheduler runs a `cron.Cron` engine. When a job triggers, it executes the registered Go function. Jobs are stored in Redis via `go-redis` for persistence across restarts.

## Adding Custom Jobs

In `cmd/chronos/main.go`:

```go
sched.AddJob("@every 10s", "my-task", func() {
    log.Info().Msg("My task executed!")
})
```

## Configuration

| Env Variable | Default | Description |
|---|---|---|
| `REDIS_ADDR` | `localhost:6379` | Redis server address |
| `PORT` | `8080` | HTTP server port |

## Project Structure

```
chronos/
├── cmd/chronos/
│   └── main.go              # Entry point
├── internal/
│   ├── scheduler/
│   │   └── scheduler.go     # Cron scheduler + Redis persistence
│   ├── api/
│   │   ├── server.go        # Chi router setup
│   │   └── handler.go       # REST handlers
│   └── types/
│       └── types.go         # Shared types
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## License

MIT — see [LICENSE](LICENSE).

---

<div align="center">
  <sub>Built with ❄️ by <a href="https://github.com/ZenHamza">ZenHamza</a></sub>
</div>

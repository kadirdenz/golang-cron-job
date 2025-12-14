## Project Overview

This project is a **Cron Job / Message Scheduler** service built with **Golang**, designed to process unsent messages at regular intervals. It uses **PostgreSQL** for persistent storage, **Redis** for caching and locks, and provides a **REST API** with **Swagger UI** for testing. The project is fully Dockerized for easy deployment.

### Key Features

- **HTTP Server:** Built with [Go Fiber](https://gofiber.io/)
- **Database:** PostgreSQL for storing messages
- **Cache & Locking:** Redis
- **Scheduler:** A ticker-based scheduler to process unsent messages at configurable intervals
- **Docker & Docker Compose:** For easy setup and deployment
- **Swagger:** Interactive API documentation

The service exposes endpoints to:

- Start or stop the scheduler
- Query messages by status

---

## Getting Started

### 1. Build and Run with Docker Compose

From the project root (where the Makefile is located), run:

```bash
make compose-up
```

This command will:

1. Build the Golang application
2. Start PostgreSQL and Redis containers
3. Apply database migrations
4. Start the Cron Job service

### 2. Stopping the Service

To stop the service and remove the containers:

```bash
make compose-down
```

## Logging

To view real-time logs of the running containers, run:

```bash
make compose-log
```

This will display logs including:

- Database and Redis connection status
- Scheduler job execution
- HTTP request logs
- Errors or warnings from the service

Example log output:

```bash
{"level":"info","msg":"connected to database","args":null}
{"level":"info","msg":"connected to redis","args":null}
{"level":"info","msg":"scheduler job executed successfully","args":null}
```

Logs help you monitor:

- Scheduler activity (jobs started, stopped, executed)
- API requests to /health, /api/scheduler/start, /api/scheduler/stop, and /api/messages/sent
- Any runtime errors or warnings

## Swagger UI

The API documentation is available via Swagger UI:

```bash
http://localhost:8080/docs#/
```

### Key Endpoints

```bash
- Health Check:
  GET /health

- Scheduler Control:
  POST /api/scheduler/start
  POST /api/scheduler/stop

- Message Queries:
  GET /api/messages/sent

> Make sure the service is running (via make compose-up) before accessing Swagger UI.
```

## Folder Structure

- `cmd/cron-job/` – Application entry point (`main.go`) and dependency injection (`wire.go`, `wire_gen.go`)
- `docker-compose.yaml` – Docker Compose setup for the app, PostgreSQL, Redis, and migrations
- `Dockerfile` – Builds the Go application
- `docs/` – Documentation and reference PDFs; Swagger files are in `infrastructure/transport/http/handler/docs`
- `infrastructure/` – Infrastructure code:
  - `config.go` – App configuration
  - `logger.go` – Logging implementation
  - `datasource/` – Database and Redis connectors, migrations, schemas
  - `api-call/` – External API clients
  - `transport/http/` – HTTP server, router, and handlers
- `internal/` – Domain logic and use-cases:
  - `message/` – Message entity, ports, and use-cases
  - `scheduler/` – Scheduler interface and ticker implementation
- `local.env` – Environment variables for DB, Redis, and scheduler
- `go.mod` / `go.sum` – Go module dependencies

## Environment Variables

All environment variables are defined in `local.env`. Adjust them as needed:

- `POSTGRES_HOST` – PostgreSQL host
- `POSTGRES_PORT` – PostgreSQL port
- `POSTGRES_USER` – PostgreSQL username
- `POSTGRES_PASSWORD` – PostgreSQL password
- `POSTGRES_DB` – PostgreSQL database name

- `REDIS_HOST` – Redis host
- `REDIS_PORT` – Redis port
- `REDIS_PASSWORD` – Redis password (if any)

- `SCHEDULER_INTERVAL` – Interval in seconds for the ticker scheduler.
  You can set it to small values like 5 or 10 seconds for debugging purposes.
  On application startup, 100 mock messages are inserted into the database,
  allowing you to observe how they are consumed by the scheduler.

> Make sure this file is present at the project root before running the service.

## Notes / Tips

- The service is fully Dockerized; you do not need to install Go, PostgreSQL, or Redis locally.
- Scheduler behavior can be debugged by adjusting `SCHEDULER_INTERVAL` in `local.env`.
- Swagger UI is accessible at http://localhost:8080/docs#/ once the service is running.
- On startup, 100 mock messages are seeded into the database, allowing you to observe consumption in real-time.
- Logs can be monitored using `make compose-log`.
- If you make changes to the database schema, add a new migration file under `infrastructure/datasource/migrations` and rebuild the migration container.
- To completely reset the environment, you can prune Docker containers and images, then run `make compose-up` again.

# Aegis Sentinel

AI-powered network security service in Go (Gin/GORM) that ingests flow logs, scores anomalies in real time, and emits actionable alerts via REST and SSE.

Highlights
- Real-time ingestion of network flow events
- Online anomaly scoring (statistical + heuristics) with configurable thresholds
- Persistent storage via GORM (SQLite by default, Postgres ready)
- REST API for events and alerts, plus SSE alert stream for dashboards
- API key authentication, structured logging, CORS and rate-safe handlers

Architecture

    +-------------------+         +-----------------------+         +------------------+
    | Network Sources   |  POST   |   Gin HTTP API        |  GORM   |   Database       |
    | (flow logs, ids)  +-------->+  /api/v1/events       +-------->+  (SQLite/PG)     |
    +-------------------+         |  /api/v1/alerts       |         +------------------+
                                  |  /api/v1/stream/...   |
                                  +-----------+-----------+
                                              |
                                              v
                                    +--------------------+
                                    | Anomaly Detector   |
                                    |  - Online stats    |
                                    |  - Z-scores        |
                                    |  - Heuristics      |
                                    +---------+----------+
                                              |
                                              v
                                         +---------+
                                         | Alerts  |
                                         |  SSE    |
                                         +---------+

Core Components
- pkg/detector: Online anomaly detector (Welford stats, EWMA, rare-port/IP novelty heuristics)
- internal/services: Ingestion and alerting orchestration
- internal/repository: Persistence via GORM
- internal/transport/http: Gin routes, handlers, SSE, middleware
- internal/config: Env-based configuration
- internal/db: DB initialization and migrations

Quick Start
1) Prerequisites
- Go 1.21+
- (Optional) Docker, Docker Compose

2) Clone and configure
- cp .env.example .env
- edit variables as needed

3) Run with SQLite (default)
- go mod tidy
- go run ./cmd/server

4) Send a test event
- curl -X POST http://localhost:8080/api/v1/events \
  -H 'Content-Type: application/json' \
  -H 'X-API-Key: local-dev-key' \
  -d '{
        "timestamp":"2026-01-01T00:00:00Z",
        "src_ip":"10.0.0.5", "dst_ip":"192.168.1.10",
        "src_port":55443, "dst_port":22, "protocol":"tcp",
        "bytes_in":1800, "bytes_out":2200, "packets":40, "duration_ms":500
      }'

5) Stream alerts (SSE)
- curl -H 'X-API-Key: local-dev-key' http://localhost:8080/api/v1/stream/alerts

Docker and Postgres (optional)
- docker compose up --build
- The API will be available at http://localhost:8080

Configuration
- APP_NAME: Service name (default: aegis-sentinel)
- HTTP_ADDR: Listen address (default: :8080)
- API_KEYS: Comma-separated API keys (default: local-dev-key)
- DB_DIALECT: sqlite or postgres (default: sqlite)
- DB_DSN:
  - sqlite example: file:aegis.db?cache=shared&_fk=1
  - postgres example: host=pg user=postgres password=postgres dbname=aegis port=5432 sslmode=disable TimeZone=UTC
- CORS_ALLOWED_ORIGINS: Comma-separated origins (default: *)
- DETECTOR_THRESHOLD: Float threshold for anomaly (default: 7.0)

API Overview
- POST /api/v1/events: Ingest single or batch events
- GET  /api/v1/events: Query events (?anomalous=true&limit=50)
- GET  /api/v1/alerts: List alerts (?status=open)
- PATCH /api/v1/alerts/:id: Update status (open|ack|resolved)
- GET  /api/v1/stream/alerts: Server-sent event stream for alerts

Security
- API key required via X-API-Key header
- CORS configurable; disable or restrict in production
- Sanitize and validate inputs; only minimal fields are accepted

Testing
- go test ./...

Project Layout
- cmd/server: Service entrypoint
- internal/config: Env configuration
- internal/db: GORM setup and migrations
- internal/models: GORM entities
- internal/repository: Data access
- internal/services: Business logic
- internal/transport/http: HTTP server, handlers, SSE, middleware
- pkg/detector: Online anomaly detection logic
- docs: OpenAPI spec and security guidance

Notes on the Detector
- The detector combines online z-scores (Welford) over bytes, packets, duration with:
  - Rare port boost (non-common ports)
  - New/rare IP novelty boost
  - EWMA burst detection for source IP activity
- The default threshold of 7.0 is conservative; tune per environment
- State is in-memory; persist and reload baselines for long-lived learning if desired

License
- MIT

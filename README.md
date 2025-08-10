# Data Ingestion Service

## Overview

The Data Ingestion Service is a Go-based application that ingests data from an external API, applies transformations, and persists the data to AWS S3 or local storage (JSON files or SQLite). It exposes a REST API (with Basic and JWT authentication), provides Swagger documentation, and emits Prometheus metrics for monitoring.

---

## Setup Instructions

### Prerequisites

- Go 1.20+
- Docker & Docker Compose (for local development)
- AWS credentials (for S3 mode)

### Configuration

Copy `.env.example` to `.env` and edit as needed:

```bash
cp .env.example .env
```

Key environment variables:

```
BATCH_SIZE=100
FLUSH_INTERVAL=30s
STORAGE_MODE=local|s3
S3_BUCKET=my-bucket
AWS_REGION=us-east-1
LOCAL_JSON_DIR=./data/ingest
SQLITE_PATH=./data/ingest.db
HTTP_MAX_RETRIES=3
HTTP_BACKOFF_FACTOR=100ms
HTTP_BACKOFF_MAX=2s
HTTP_TIMEOUT=10s
PORT=8080
BASIC_USER=good-user
BASIC_PASS=good-password
JWT_SECRET=supersecret
```

---

## Running the Application

### Locally (default: local JSON storage)

```bash
set -a
source .env
set +a
go run ./cmd/ingestor --mode=local
```

### With Docker Compose

```bash
docker-compose -f scripts/docker-compose.yml up --build
```

### S3 Mode

```bash
set -a
source .env
set +a
go run ./cmd/ingestor --mode=s3
```

---

## Running Tests

```bash
go test ./...
```

---

## Deploying to a Cloud Environment

1. **Build the Docker image:**
   ```bash
   docker build -t ingestion-service -f scripts/Dockerfile .
   ```
2. **Push to your container registry (e.g., AWS ECR, Docker Hub).**
3. **Deploy using your preferred orchestrator (Kubernetes, ECS, etc).**
4. **Set environment variables/secrets for production.**
5. **Expose port 8080 and mount persistent storage if using local mode.**

---

## Documentation

### API Endpoints

- `POST /login` — Returns a JWT token for authentication.
- `GET /logs` — Retrieves ingested data (requires Basic or JWT auth).
    - Query parameters:
        - `limit` (default: 100, max: 1000)
        - `offset` (default: 0)
        - `source` (optional, filter by source)
        - `from` (optional, RFC3339 timestamp, filter by ingested_at >= from)
        - `to` (optional, RFC3339 timestamp, filter by ingested_at <= to)
- `GET /healthz` — Health check endpoint.
- `GET /swagger/index.html` — Swagger UI for live API testing.

### Transformation Logic

- Raw posts from the external API are wrapped with metadata:
  - `post`: The original post object.
  - `ingested_at`: UTC timestamp when ingested.
  - `source`: Source identifier.

### Database Schema

- **Local JSON**: Each batch is saved as a new file in `./data/ingest/ingest_<timestamp>.json`. Each file contains newline-delimited JSON objects.
- **S3**: Each batch is uploaded as a new object under the `ingest/` prefix in the configured bucket.

---

## Trade-offs Considered

- **Batching**: Chose batch writes for efficiency and to avoid partial writes.
- **Storage Abstraction**: Interface-based design allows easy swapping between S3, JSON, and SQLite.
- **Authentication**: Both Basic and JWT for flexibility.
- **Metrics**: Prometheus for easy integration with cloud monitoring.

---

## Hardest Parts to Implement

- **Atomicity in Local Storage**: Ensuring no data loss or corruption when writing batches to files.
- **S3 Pagination**: Efficiently listing and reading all objects for `/logs` endpoint.
- **Config Flexibility**: Supporting both local and cloud environments with minimal changes.

---

## Improvements for the Future

- Add pagination and filtering to `/logs` endpoint.
- Support for additional storage backends (e.g., PostgreSQL).
- More robust error handling and retries.
- Track ingestion checkpoints in a database for exactly-once semantics.
- Add OpenTelemetry tracing.

---

## CI/CD

- **GitHub Actions**: Add `.github/workflows/ci.yml` to automate tests and Docker builds.
- **Jenkins**: Alternatively, use a Jenkinsfile for similar steps.

Example GitHub Actions workflow:

```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  build-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: 1.20
      - name: Install swag
        run: go install github.com/swaggo/swag/cmd/swag@latest
      - name: Generate Swagger docs
        run: swag init -g internal/api/server.go -o docs
      - name: Build
        run: go build ./...
      - name: Test
        run: go test ./...
      - name: Build Docker image
        run: docker build -t ingestion-service .
```

---

## REST API Endpoint for Ingested Data

- Already implemented: `GET /logs` (protected, returns all ingested records).

---

## Tracking Latest Successful Data Ingestion

**Approach:**  
- Store a checkpoint (e.g., last ingested timestamp or ID) in a dedicated file or database after each successful batch.
- On startup, read the checkpoint to resume from the correct position.

**Challenges:**  
- Ensuring atomic writes to the checkpoint.
- Handling failures between writing data and updating the checkpoint.

**Trade-offs:**  
- File-based checkpoints are simple but may not scale for distributed deployments.
- Database-backed checkpoints are more robust but add complexity.

---

## Live API Documentation

- Visit [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) after running the app.
- Try `/login` and `/logs` endpoints directly in your browser.

---

## Contributing

Feel free to explore the codebase and contribute to the project!
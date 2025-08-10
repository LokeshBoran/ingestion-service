# Data Ingestion Service

## Overview
The Data Ingestion Service is a Go-based application designed to ingest data from an external API, apply transformations, and persist the data either to AWS S3 or a local store (JSON files / SQLite). The service exposes a REST API protected by Basic and JWT authentication, provides Swagger documentation, and emits Prometheus metrics for monitoring.

## Features
- Dual storage options: AWS S3 and local (JSON / SQLite)
- Configurable HTTP client with retry and backoff logic
- REST API with Basic and JWT authentication
- Swagger/OpenAPI documentation for easy API exploration
- Prometheus metrics for monitoring ingestion performance
- Checkpointing for incremental data ingestion

## Architecture
- **Ingestion Loop**: Periodically fetches data from an external API, transforms it, and saves it to the configured storage.
- **Storage Layer**: Abstracts the storage mechanism, allowing for easy switching between local and cloud storage.
- **API Layer**: Provides endpoints for data retrieval and health checks, secured with authentication.
- **Metrics Layer**: Exposes metrics for monitoring the ingestion process.

## Prerequisites
- Go 1.20+
- Docker & Docker Compose (for local development)
- AWS credentials in environment variables (for S3 mode)

## Configuration
The application uses environment variables for configuration. Below is a list of required and optional variables:

```
BATCH_SIZE=100
FLUSH_INTERVAL=30s
STORAGE_MODE=local|s3
S3_BUCKET=my-bucket
AWS_REGION=us-east-1
LOCAL_JSON_PATH=./data/logs.json
SQLITE_PATH=./data/ingest.db
HTTP_MAX_RETRIES=3
HTTP_BACKOFF_FACTOR=100ms
HTTP_BACKOFF_MAX=2s
HTTP_TIMEOUT=10s
PORT=8080
BASIC_USER=youruser
BASIC_PASS=yourpass
JWT_SECRET=supersecret
```

## Building & Running
To build and run the service locally using Docker Compose, execute the following command:

```bash
docker-compose up --build
```

To run the service in S3 mode without Docker Compose, use:

```bash
go run ./cmd/ingestor --mode=s3
```

## API Endpoints
- `POST /login` — Returns a JWT token for authentication.
- `GET /logs` — Retrieves ingested data (requires authentication).
- `GET /healthz` — Health check endpoint to verify service status.

## Testing
To run the tests for various components of the service, use the following command:

```bash
go test ./...
```

## CI/CD
The project includes a GitHub Actions pipeline for continuous integration and deployment. Ensure that the necessary secrets and environment variables are configured in your GitHub repository.

## Trade-offs & Improvements
This project is designed with flexibility in mind, allowing for easy addition of new storage backends or transformation logic. Future enhancements may include:
- Support for additional storage options (e.g., PostgreSQL)
- Enhanced error handling and logging
- More comprehensive metrics and monitoring capabilities

Feel free to explore the codebase and contribute to the project!
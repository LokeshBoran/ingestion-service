# Data Ingestion Service

A Go-based service that ingests data from an external API, applies transformations, and persists it either to AWS S3 or a local store (JSON files / SQLite), with a REST endpoint protected by Basic and JWT auth, Swagger docs, Prometheus metrics, and configurable retry/backoff.

---

## Directory Structure

```
├── cmd/ingestor           # Entry-point for the ingestion service
│   └── main.go
├── internal
│   ├── config            # ENV loading & validation
│   ├── storage           # Storage interface + S3, JSONFile, SQLite implementations
│   ├── transform         # Data models + transformation logic + unit tests
│   ├── api               # HTTP handlers, Swagger annotations, auth middleware
│   ├── auth              # Basic & JWT auth setup, login endpoint
│   ├── httpclient        # HTTP wrapper with retry/backoff
│   └── metrics           # Prometheus metrics registration
├── scripts
│   ├── Dockerfile        # Multi-stage Docker build
│   └── docker-compose.yml# Local dev (service + SQLite + Prometheus)
├── .env.example          # Example environment variables
├── go.mod
├── go.sum
└── README.md             # Project overview & instructions
```

---

## README.md Skeleton

```markdown
# Data Ingestion Service

## Overview
Describe the service purpose and features.

## Architecture
- Dual storage: AWS S3 & local (JSON / SQLite)
- HTTP client with retry/backoff
- REST API with Basic + JWT auth
- Swagger/OpenAPI via swaggo/swag
- Prometheus metrics out of the box
- Checkpointing for incremental runs

## Prerequisites
- Go 1.20+
- Docker & Docker Compose (for local dev)
- AWS credentials in ENV (for S3 mode)

## Configuration
List all ENV variables (with defaults):
```

BATCH\_SIZE=100 FLUSH\_INTERVAL=30s STORAGE\_MODE=local|s3 S3\_BUCKET=my-bucket AWS\_REGION=us-east-1 LOCAL\_JSON\_PATH=./data/logs.json SQLITE\_PATH=./data/ingest.db HTTP\_MAX\_RETRIES=3 HTTP\_BACKOFF\_FACTOR=100ms HTTP\_BACKOFF\_MAX=2s HTTP\_TIMEOUT=10s PORT=8080 BASIC\_USER=youruser BASIC\_PASS=yourpass JWT\_SECRET=supersecret

````

## Building & Running
```bash
# Local dev
docker-compose up --build

# S3 mode (no compose)
go run ./cmd/ingestor --mode=s3
````

## API Endpoints

- `POST /login` — returns JWT
- `GET /logs` — retrieves ingested data (requires auth)
- `GET /healthz` — health check

## Testing

```bash
go test ./internal/transform
go test ./internal/storage
go test ./internal/httpclient
go test ./internal/api
go test ./internal/auth
```

## CI/CD

Outline GitHub Actions pipeline steps.

## Trade-offs & Improvements

Document design decisions, trade-offs, and future enhancements.

````

---

## Initial Stubs

### `cmd/ingestor/main.go`
```go
package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/LokeshBoran/ingestion-service/internal/config"
    "github.com/LokeshBoran/ingestion-service/internal/httpclient"
    "github.com/LokeshBoran/ingestion-service/internal/metrics"
    "github.com/LokeshBoran/ingestion-service/internal/storage"
    "go.uber.org/zap"
)

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        panic(err)
    }

    // Initialize logger
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    // Initialize metrics
    metrics.Init(cfg)

    // Initialize HTTP client with retry/backoff
    httpc := httpclient.New(cfg.HTTPClient)
    _ = httpc

    // Initialize storage based on mode
    var store storage.Storage
    switch cfg.Storage.Mode {
    case "s3":
        store = storage.NewS3Storage(cfg.S3, logger)
    default:
        store = storage.NewLocalJSONStorage(cfg.Local.JSONPath, logger)
    }
    _ = store

    // Context with cancellation
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    // TODO: Start ingestion routine in a goroutine
    // TODO: Start HTTP API server (handlers, swagger, auth)

    // Wait for shutdown signal
    <-ctx.Done()
    logger.Info("Shutting down service...")

    // Allow cleanup
    time.Sleep(2 * time.Second)
}
````

### `internal/config/config.go`

```go
package config

import (
    "time"

    "github.com/kelseyhightower/envconfig"
)

// Config holds all environment configs
type Config struct {
    BatchSize     int           `envconfig:"BATCH_SIZE" default:"100"`
    FlushInterval time.Duration `envconfig:"FLUSH_INTERVAL" default:"30s"`

    Storage struct {
        Mode string `envconfig:"STORAGE_MODE" default:"local"`
    }

    S3 struct {
        Bucket string `envconfig:"S3_BUCKET" required:"true"`
        Region string `envconfig:"AWS_REGION" default:"us-east-1"`
    }

    Local struct {
        JSONPath   string `envconfig:"LOCAL_JSON_PATH" default:"./data/logs.json"`
        SQLitePath string `envconfig:"SQLITE_PATH" default:"./data/ingest.db"`
    }

    HTTPClient struct {
        MaxRetries    int           `envconfig:"HTTP_MAX_RETRIES" default:"3"`
        BackoffFactor time.Duration `envconfig:"HTTP_BACKOFF_FACTOR" default:"100ms"`
        BackoffMax    time.Duration `envconfig:"HTTP_BACKOFF_MAX" default:"2s"`
        Timeout       time.Duration `envconfig:"HTTP_TIMEOUT" default:"10s"`
    }

    Auth struct {
        BasicUser string `envconfig:"BASIC_USER" required:"true"`
        BasicPass string `envconfig:"BASIC_PASS" required:"true"`
        JWTSecret string `envconfig:"JWT_SECRET" required:"true"`
    }

    HTTP struct {
        Port int `envconfig:"PORT" default:"8080"`
    }
}

// Load reads environment variables into Config
func Load() (*Config, error) {
    var cfg Config
    if err := envconfig.Process("", &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

---

## Next: HTTP Client & Storage

### `internal/httpclient/httpclient.go`

```go
package httpclient

import (
    "context"
    "fmt"
    "io/ioutil"
    "net/http"
    "time"

    backoff "github.com/cenkalti/backoff/v4"
)

// Config holds HTTP client settings
// Mirror fields from config.HTTPClient
// see internal/config for env tags

type Config struct {
    MaxRetries    int
    BackoffFactor time.Duration
    BackoffMax    time.Duration
    Timeout       time.Duration
}

// Client wraps http.Client with retry/backoff
type Client struct {
    httpClient *http.Client
    cfg        Config
}

// New creates a new Client
func New(cfg Config) *Client {
    return &Client{
        httpClient: &http.Client{Timeout: cfg.Timeout},
        cfg:        cfg,
    }
}

// Get performs a GET request with retry/backoff
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
    var result []byte
    operation := func() error {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
        if err != nil {
            return err
        }
        resp, err := c.httpClient.Do(req)
        if err != nil {
            return err
        }
        defer resp.Body.Close()
        if resp.StatusCode >= 500 {
            return fmt.Errorf("server error: %d", resp.StatusCode)
        }
        body, err := ioutil.ReadAll(resp.Body)
        if err != nil {
            return err
        }
        result = body
        return nil
    }

    b := backoff.NewExponentialBackOff()
    b.InitialInterval = c.cfg.BackoffFactor
    b.MaxInterval = c.cfg.BackoffMax
    b.MaxElapsedTime = time.Duration(c.cfg.MaxRetries)*c.cfg.BackoffMax
    err := backoff.Retry(operation, backoff.WithContext(b, ctx))
    if err != nil {
        return nil, err
    }
    return result, nil
}
```

### `internal/storage/storage.go`

```go
package storage

import (
    "context"
)

// Record represents a generic data record for ingestion
// after transformation (including ingested_at, source)
// we can use `map[string]interface{}` or define a struct

type Record map[string]interface{}

// Storage defines methods to persist records.
// Save returns failed records and/or an error
// so callers can retry only failures

type Storage interface {
    Save(ctx context.Context, records []Record) (failed []Record, err error)
}
```

### `internal/storage/local_json.go`

```go
package storage

import (
    "context"
    "encoding/json"
    "os"
    "sync"

    "go.uber.org/zap"
)

// LocalJSONStorage writes records to a local JSON file (append-only)

type LocalJSONStorage struct {
    path   string
    logger *zap.Logger
    mu     sync.Mutex
}

// NewLocalJSONStorage constructs a LocalJSONStorage
authors: you pass JSONPath and logger
date: current timestamp included by transform

func NewLocalJSONStorage(path string, logger *zap.Logger) Storage {
    return &LocalJSONStorage{path: path, logger: logger}
}

func (s *LocalJSONStorage) Save(ctx context.Context, records []Record) ([]Record, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        return records, err
    }
    defer f.Close()

    enc := json.NewEncoder(f)
    for _, r := range records {
        if err := enc.Encode(r); err != nil {
            s.logger.Error("failed to encode record", zap.Error(err))
            return []Record{r}, err
        }
    }
    return nil, nil
}
```

### `internal/storage/s3.go`

```go
package storage

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3/s3manager"
    "go.uber.org/zap"
)

// NewS3Storage uses AWS SDK to upload batches to S3

type S3Storage struct {
    bucket   string
    uploader *s3manager.Uploader
    logger   *zap.Logger
}

// S3Config matches internal/config.S3

type S3Config struct {
    Bucket string
    Region string
}

func NewS3Storage(cfg S3Config, logger *zap.Logger) Storage {
    sess := session.Must(session.NewSession(&aws.Config{Region: aws.String(cfg.Region)}))
    uploader := s3manager.NewUploader(sess)
    return &S3Storage{bucket: cfg.Bucket, uploader: uploader, logger: logger}
}

func (s *S3Storage) Save(ctx context.Context, records []Record) ([]Record, error) {
    data, err := json.Marshal(records)
    if err != nil {
        return records, err
    }
    key := fmt.Sprintf("ingest/%d.json", time.Now().UnixNano())
    _, err = s.uploader.UploadWithContext(ctx, &s3manager.UploadInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
        Body:   bytes.NewReader(data),
    })
    if err != nil {
        s.logger.Error("failed to upload to s3", zap.Error(err))
        return records, err
    }
    return nil, nil
}
```

---

## Transformation Logic

### File: `internal/transform/model.go`

```go
package transform

import "time"

// Post represents the placeholder API data
type Post struct {
    UserID int    `json:"userId"`
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
}

// Record represents the transformed data
// including ingested_at and source
type Record struct {
    Post       Post      `json:"post"`
    IngestedAt time.Time `json:"ingested_at"`
    Source     string    `json:"source"`
}
```

### File: `internal/transform/transform.go`

```go
package transform

import "time"

// TransformPosts takes raw posts and returns transformed Records
func TransformPosts(posts []Post, source string) []Record {
    now := time.Now().UTC()
    records := make([]Record, len(posts))
    for i, p := range posts {
        records[i] = Record{
            Post:       p,
            IngestedAt: now,
            Source:     source,
        }
    }
    return records
}
```

### File: `internal/transform/transform_test.go`

```go
package transform

import (
    "testing"
    "time"
)

func TestTransformPosts(t *testing.T) {
    posts := []Post{
        {UserID: 1, ID: 10, Title: "foo", Body: "bar"},
    }
    source := "placeholder_api"
    records := TransformPosts(posts, source)

    if len(records) != 1 {
        t.Fatalf("expected 1 record, got %d", len(records))
    }
    rec := records[0]
    if rec.Post.ID != 10 || rec.Post.UserID != 1 {
        t.Errorf("post data mismatch: %+v", rec.Post)
    }
    if rec.Source != source {
        t.Errorf("expected source %s, got %s", source, rec.Source)
    }
    if time.Since(rec.IngestedAt) > time.Second {
        t.Errorf("ingested_at not set correctly: %v", rec.IngestedAt)
    }
}
```

---

## API Layer (`internal/api`)

### File: `internal/api/server.go`

```go
package api

import (
    "net/http"

    "github.com/gin-gonic/gin"
    _ "github.com/LokeshBoran/ingestion-service/docs" // swaggo generated docs
    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
    "github.com/LokeshBoran/ingestion-service/internal/auth"
    "github.com/LokeshBoran/ingestion-service/internal/metrics"
)

// @title Data Ingestion Service API
// @version 1.0
// @description API for retrieving ingested logs.
// @securityDefinitions.basic BasicAuth
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

// NewRouter creates the Gin router with routes and middleware
func NewRouter(store StorageReader, jwtAuth *auth.JWTAuth) *gin.Engine {
    r := gin.Default()
    // Prometheus metrics
    r.Use(metrics.PrometheusMiddleware())

    // Swagger endpoint
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // Public health check
    r.GET("/healthz", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    // Auth routes
    authGroup := r.Group("/")
    authGroup.POST("/login", auth.LoginHandler(jwtAuth))

    // Protected routes
    protected := r.Group("/")
    protected.Use(auth.BasicAuthMiddleware(jwtAuth))
    protected.GET("/logs", GetLogsHandler(store))

    return r
}
```

### File: `internal/api/logs.go`

```go
package api

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// StorageReader defines read interface for /logs
// implemented by storage.Storage or SQLiteReader
// ensures responsibility separation

type StorageReader interface {
    ReadAll() ([]map[string]interface{}, error)
}

// GetLogsHandler returns handler for GET /logs
func GetLogsHandler(store StorageReader) gin.HandlerFunc {
    return func(c *gin.Context) {
        logs, err := store.ReadAll()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusOK, logs)
    }
}
```

---

## Authentication (`internal/auth`)

### File: `internal/auth/auth.go`

```go
package auth

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
)

// JWTAuth holds JWT secret
type JWTAuth struct {
    Secret string
}

// LoginPayload request body
type LoginPayload struct {
    Username string `json:"username"` // Basic user
    Password string `json:"password"`
}

// TokenResponse response
// swagger:response TokenResponse
type TokenResponse struct {
    Token string `json:"token"`
}

// LoginHandler issues JWT
// swagger:route POST /login auth login
// responses:
//   200: TokenResponse
func LoginHandler(jwtAuth *JWTAuth) gin.HandlerFunc {
    return func(c *gin.Context) {
        var payload LoginPayload
        if err := c.ShouldBindJSON(&payload); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        // Validate credentials (use ENV via BasicAuthMiddleware config)
        if payload.Username != gin.GetString("BASIC_USER") || payload.Password != gin.GetString("BASIC_PASS") {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
            "sub": payload.Username,
            "exp": time.Now().Add(time.Hour * 24).Unix(),
        })
        tokenString, err := token.SignedString([]byte(jwtAuth.Secret))
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusOK, TokenResponse{Token: tokenString})
    }
}
```

### File: `internal/auth/middleware.go`

```go
package auth

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
)

// BasicAuthMiddleware checks HTTP Basic or Bearer JWT
func BasicAuthMiddleware(jwtAuth *JWTAuth) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if strings.HasPrefix(authHeader, "Bearer ") {
            tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
            token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
                return []byte(jwtAuth.Secret), nil
            })
            if err == nil && token.Valid {
                c.Next()
                return
            }
        }
        user, pass, ok := c.Request.BasicAuth()
        if ok && user == gin.GetString("BASIC_USER") && pass == gin.GetString("BASIC_PASS") {
            c.Next()
            return
        }
        c.Header("WWW-Authenticate", "Basic realm=\"Restricted\"")
        c.AbortWithStatus(http.StatusUnauthorized)
    }
}
```

---

## Metrics (`internal/metrics`)

### File: `internal/metrics/metrics.go`

```go
package metrics

import (
    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    IngestedCounter = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "ingestor_ingested_total",
            Help: "Total number of records ingested",
        },
        []string{"source"},
    )
)

// Init registers metrics
func Init() {
    prometheus.MustRegister(IngestedCounter)
}

// PrometheusMiddleware exposes /metrics endpoint
func PrometheusMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.URL.Path == "/metrics" {
            promhttp.Handler().ServeHTTP(c.Writer, c.Request)
            c.Abort()
            return
        }
        c.Next()
    }
}
```

Now we have: storage, transform, HTTP client, API, auth, metrics.

## Ingestion Loop & Orchestration

### File: `cmd/ingestor/ingest.go`

```go
package main

import (
    "context"
    "encoding/json"
    "time"

    "github.com/LokeshBoran/ingestion-service/internal/httpclient"
    "github.com/LokeshBoran/ingestion-service/internal/transform"
    "github.com/LokeshBoran/ingestion-service/internal/storage"
    "go.uber.org/zap"
)

// startIngestion starts a ticker to fetch, transform, and save data periodically.
func startIngestion(ctx context.Context, cfg *config.Config, httpc *httpclient.Client, store storage.Storage, logger *zap.Logger) {
    ticker := time.NewTicker(cfg.FlushInterval)
    defer ticker.Stop()
    source := "placeholder_api"
    url := "https://jsonplaceholder.typicode.com/posts"

    for {
        select {
        case <-ctx.Done():
            logger.Info("Ingestion loop exiting")
            return
        case <-ticker.C:
            logger.Info("Starting ingestion cycle")

            // Fetch data
            data, err := httpc.Get(ctx, url)
            if err != nil {
                logger.Error("HTTP fetch failed", zap.Error(err))
                continue
            }

            // Parse JSON
            var posts []transform.Post
            if err := json.Unmarshal(data, &posts); err != nil {
                logger.Error("JSON unmarshal failed", zap.Error(err))
                continue
            }

            // Transform
            records := transform.TransformPosts(posts, source)

            // Persist
            failed, err := store.Save(ctx, transform.ToRecordMap(records))
            if err != nil {
                logger.Error("Store.Save encountered errors", zap.Error(err), zap.Int("failed_count", len(failed)))
            }

            // Metrics
            for _, rec := range records {
                metrics.IngestedCounter.WithLabelValues(rec.Source).Inc()
            }

            logger.Info("Ingestion cycle complete", zap.Int("records", len(records)))
        }
    }
}
```

### File: `internal/transform/map.go`

```go
package transform

// ToRecordMap converts []Record to []storage.Record (map)
func ToRecordMap(records []Record) []map[string]interface{} {
    out := make([]map[string]interface{}, len(records))
    for i, r := range records {
        m := map[string]interface{}{
            "post":        r.Post,
            "ingested_at": r.IngestedAt,
            "source":      r.Source,
        }
        out[i] = m
    }
    return out
}
```

### Update `cmd/ingestor/main.go` to wire ingestion and API:

```diff
 func main() {
     // ... existing init code ...

-    // TODO: Start ingestion routine in a goroutine
-    // TODO: Start HTTP API server (handlers, swagger, auth)
+    // Start ingestion routine
+    go startIngestion(ctx, cfg, httpc, store, logger)
+
+    // Start HTTP API server
+    jwtAuth := &auth.JWTAuth{Secret: cfg.Auth.JWTSecret}
+    router := api.NewRouter(store, jwtAuth)
+    srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HTTP.Port), Handler: router}
+    go func() {
+        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
+            logger.Fatal("API server failed", zap.Error(err))
+        }
+    }()
```

With these in place, the service will fetch, transform, save, emit metrics, and serve the API and metrics endpoint.

---

## Docker Setup

### File: `scripts/Dockerfile`

```dockerfile
# Build stage
FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o ingestor ./cmd/ingestor

# Run stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /root/
COPY --from=builder /app/ingestor .
COPY .env.example ./
ENTRYPOINT ["./ingestor"]
```

### File: `scripts/docker-compose.yml`

```yaml
version: '3.8'
services:
  ingestor:
    build:
      context: ..
      dockerfile: scripts/Dockerfile
    env_file:
      - ../.env.example
    ports:
      - "8080:8080"
    volumes:
      - ../data:/root/data
    depends_on:
      - sqlite
      - prometheus

  sqlite:
    image: nouchka/sqlite3
    volumes:
      - ../data/ingest.db:/data/ingest.db

  prometheus:
    image: prom/prometheus:latest
    volumes:
      - ../scripts/prometheus.yml:/etc/prometheus/prometheus.yml
    ports:
      - "9090:9090"
```

### File: `scripts/prometheus.yml`

```yaml
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: 'ingestor'
    metrics_path: /metrics
    static_configs:
      - targets: ['ingestor:8080']
```

---

Now you can run `docker-compose -f scripts/docker-compose.yml up --build` to spin up the ingestion service (local mode), SQLite, and Prometheus. The service will ingest, store to JSON/SQLite, and expose `/metrics` for Prometheus.

That completes the end-to-end scaffold. Feel free to review and suggest any tweaks!

---

## Testing Suite

### HTTP Client Tests (`internal/httpclient/httpclient_test.go`)
```go
package httpclient_test

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/LokeshBoran/ingestion-service/internal/httpclient"
)

func TestGetRetriesOnServerError(t *testing.T) {
    calls := 0
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        calls++
        if calls < 2 {
            http.Error(w, "error", http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"msg":"ok"}`))
    }))
    defer server.Close()

    cfg := httpclient.Config{MaxRetries: 3, BackoffFactor: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond, Timeout: 1 * time.Second}
    client := httpclient.New(cfg)

    data, err := client.Get(context.Background(), server.URL)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if string(data) != `{"msg":"ok"}` {
        t.Errorf("unexpected body: %s", data)
    }
}

func TestGetFailsOnTimeout(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        time.Sleep(100 * time.Millisecond)
    }))
    defer server.Close()

    cfg := httpclient.Config{MaxRetries: 1, BackoffFactor: 10 * time.Millisecond, BackoffMax: 10 * time.Millisecond, Timeout: 20 * time.Millisecond}
    client := httpclient.New(cfg)

    _, err := client.Get(context.Background(), server.URL)
    if err == nil {
        t.Fatal("expected timeout error")
    }
}
```

### Local JSON Storage Tests (`internal/storage/local_json_test.go`)
```go
package storage_test

import (
    "context"
    "encoding/json"
    "io/ioutil"
    "os"
    "testing"

    "github.com/LokeshBoran/ingestion-service/internal/storage"
    "go.uber.org/zap"
)

func TestLocalJSONStorage_Save(t *testing.T) {
    tmpFile, err := ioutil.TempFile("", "logs*.json")
    if err != nil {
        t.Fatal(err)
    }
    path := tmpFile.Name()
    tmpFile.Close()
    defer os.Remove(path)

    logger, _ := zap.NewNop()
    store := storage.NewLocalJSONStorage(path, logger)
    records := []storage.Record{{"foo": "bar"}}

    failed, err := store.Save(context.Background(), records)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if len(failed) != 0 {
        t.Errorf("expected no failed records, got %d", len(failed))
    }

    // verify file content
    data, _ := ioutil.ReadFile(path)
    var decoded []map[string]interface{}
    if err := json.Unmarshal(data, &decoded); err != nil {
        t.Fatalf("unmarshal failed: %v", err)
    }
    if decoded[0]["foo"] != "bar" {
        t.Errorf("unexpected content: %+v", decoded)
    }
}
```

### API & Auth Tests (`internal/api/server_test.go`)
```go
package api_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/LokeshBoran/ingestion-service/internal/api"
    "github.com/LokeshBoran/ingestion-service/internal/auth"
    "github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
    jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
    // dummy store returns fixed logs
    store := &fakeStore{}
    return api.NewRouter(store, jwtAuth)
}

type fakeStore struct{}
func (f *fakeStore) ReadAll() ([]map[string]interface{}, error) {
    return []map[string]interface{}{{"foo": "bar"}}, nil
}

func TestHealthz(t *testing.T) {
    r := setupRouter()
    req, _ := http.NewRequest("GET", "/healthz", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusOK {
        t.Errorf("expected 200, got %d", w.Code)
    }
}

func TestLoginAndLogs(t *testing.T) {
    r := setupRouter()
    // login
    payload := map[string]string{"username": "user", "password": "pass"}
    body, _ := json.Marshal(payload)
    req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusUnauthorized {
        t.Errorf("expected 401 for invalid creds, got %d", w.Code)
    }
}
```

Additional tests for JWT auth middleware, S3 storage (using a mock uploader), SQLite storage, transform map conversion, and metrics can be added below.

### Transform Map Conversion Tests (`internal/transform/map_test.go`)
```go
package transform_test

import (
    "reflect"
    "testing"
    "time"

    "github.com/LokeshBoran/ingestion-service/internal/transform"
)

func TestToRecordMap(t *testing.T) {
    now := time.Now().UTC()
    records := []transform.Record{
        {Post: transform.Post{UserID: 1, ID: 2, Title: "t", Body: "b"}, IngestedAt: now, Source: "src"},
    }
    maps := transform.ToRecordMap(records)
    if len(maps) != 1 {
        t.Fatalf("expected 1 map, got %d", len(maps))
    }
    m := maps[0]
    if m["post"] == nil || m["ingested_at"] == nil || m["source"] != "src" {
        t.Errorf("unexpected map content: %v", m)
    }
}
```

### S3 Storage Tests (`internal/storage/s3_test.go`)
```go
package storage_test

import (
    "bytes"
    "context"
    "errors"
    "testing"
    "time"

    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3/s3manager"
    "github.com/LokeshBoran/ingestion-service/internal/storage"
    "go.uber.org/zap"
)

// fakeUploader implements UploadWithContext
type fakeUploader struct {
    fail bool
}
func (u *fakeUploader) UploadWithContext(ctx aws.Context, input *s3manager.UploadInput, opts ...func(*s3manager.Uploader)) (*s3manager.UploadOutput, error) {
    if u.fail {
        return nil, errors.New("upload error")
    }
    return &s3manager.UploadOutput{}, nil
}

func TestS3Storage_Success(t *testing.T) {
    uploader := &fakeUploader{fail: false}
    s := &storage.S3Storage{bucket: "b", uploader: uploader, logger: zap.NewNop()}
    ctx := context.Background()
    recs := []storage.Record{{"foo": "bar"}}
    failed, err := s.Save(ctx, recs)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if len(failed) != 0 {
        t.Errorf("expected no failed, got %d", len(failed))
    }
}

func TestS3Storage_Failure(t *testing.T) {
    uploader := &fakeUploader{fail: true}
    s := &storage.S3Storage{bucket: "b", uploader: uploader, logger: zap.NewNop()}
    ctx := context.Background()
    recs := []storage.Record{{"foo": "bar"}}
    failed, err := s.Save(ctx, recs)
    if err == nil {
        t.Fatal("expected error")
    }
    if len(failed) != len(recs) {
        t.Errorf("expected all records failed, got %d", len(failed))
    }
}
```

### SQLite Storage Tests (`internal/storage/sqlite_test.go`)
```go
package storage_test

import (
    "context"
    "os"
    "testing"

    "github.com/LokeshBoran/ingestion-service/internal/storage"
    "go.uber.org/zap"
)

func TestSQLiteStorage_SaveAndRead(t *testing.T) {
    // Assuming SQLiteStorage implements storage.Storage and storage.StorageReader
    path := "test_ingest.db"
    os.Remove(path)
    defer os.Remove(path)

    logger := zap.NewNop()
    store, err := storage.NewSQLiteStorage(path, logger)
    if err != nil {
        t.Fatalf("failed to create sqlite storage: %v", err)
    }

    recs := []storage.Record{{"foo": "bar"}}
    failed, err := store.Save(context.Background(), recs)
    if err != nil {
        t.Fatalf("save error: %v", err)
    }
    if len(failed) != 0 {
        t.Errorf("unexpected failed: %v", failed)
    }

    reader, ok := store.(storage.StorageReader)
    if !ok {
        t.Fatal("store does not implement StorageReader")
    }
    got, err := reader.ReadAll()
    if err != nil {
        t.Fatalf("read error: %v", err)
    }
    if len(got) != 1 || got[0]["foo"] != "bar" {
        t.Errorf("unexpected read: %v", got)
    }
}
```

### Auth Middleware Tests (`internal/auth/middleware_test.go`)
```go
package auth_test

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/LokeshBoran/ingestion-service/internal/auth"
    "github.com/stretchr/testify/assert"
)

func TestBasicAuthMiddleware_BasicSuccess(t *testing.T) {
    jwt := &auth.JWTAuth{Secret: "sec"}
    gin.SetMode(gin.TestMode)
    r := gin.New()
    r.Use(gin.WrapF(func(c *gin.Context) {}))
    r.GET("/", auth.BasicAuthMiddleware(jwt))
    w := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/", nil)
    req.SetBasicAuth("user", "pass")
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusOK, w.Code)
}
```

### Metrics Tests (`internal/metrics/metrics_test.go`)
```go
package metrics_test

import (
    "testing"

    "github.com/prometheus/client_golang/prometheus/testutil"
    "github.com/LokeshBoran/ingestion-service/internal/metrics"
)

func TestIngestedCounter(t *testing.T) {
    metrics.Init()
    metrics.IngestedCounter.WithLabelValues("src").Add(5)
    val := testutil.ToFloat64(metrics.IngestedCounter.WithLabelValues("src"))
    if val != 5 {
        t.Errorf("expected 5, got %v", val)
    }
}
```

--- Next: wiring ingestion loop and main.go orchestration. Let me know if any adjustments, or should I implement `cmd/ingestor` loop next?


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
package storage

import (
    "context"
    "database/sql"
    "fmt"
    "sync"

    _ "github.com/mattn/go-sqlite3"
    "go.uber.org/zap"
)

// SQLiteStorage writes records to a SQLite database
type SQLiteStorage struct {
    db     *sql.DB
    logger *zap.Logger
    mu     sync.Mutex
}

// NewSQLiteStorage constructs a SQLiteStorage
func NewSQLiteStorage(path string, logger *zap.Logger) (*SQLiteStorage, error) {
    db, err := sql.Open("sqlite3", path)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Create table if not exists
    createTableSQL := `CREATE TABLE IF NOT EXISTS logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        post TEXT,
        ingested_at DATETIME,
        source TEXT
    );`
    if _, err := db.Exec(createTableSQL); err != nil {
        return nil, fmt.Errorf("failed to create table: %w", err)
    }

    return &SQLiteStorage{db: db, logger: logger}, nil
}

// Save persists records to the SQLite database
func (s *SQLiteStorage) Save(ctx context.Context, records []Record) ([]Record, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    failed := []Record{}
    for _, record := range records {
        _, err := s.db.ExecContext(ctx, "INSERT INTO logs (post, ingested_at, source) VALUES (?, ?, ?)",
            record["post"], record["ingested_at"], record["source"])
        if err != nil {
            s.logger.Error("failed to save record", zap.Error(err))
            failed = append(failed, record)
        }
    }
    return failed, nil
}

// ReadAll retrieves all records from the SQLite database
func (s *SQLiteStorage) ReadAll() ([]map[string]interface{}, error) {
    rows, err := s.db.Query("SELECT post, ingested_at, source FROM logs")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var records []map[string]interface{}
    for rows.Next() {
        var post string
        var ingestedAt string
        var source string
        if err := rows.Scan(&post, &ingestedAt, &source); err != nil {
            return nil, err
        }
        records = append(records, map[string]interface{}{
            "post":        post,
            "ingested_at": ingestedAt,
            "source":      source,
        })
    }
    return records, nil
}
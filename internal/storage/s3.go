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

type S3Storage struct {
    bucket   string
    uploader *s3manager.Uploader
    logger   *zap.Logger
}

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
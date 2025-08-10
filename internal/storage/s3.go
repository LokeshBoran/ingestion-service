package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"go.uber.org/zap"
)

// S3Storage implements the Storage interface for AWS S3
type S3Storage struct {
	bucket   string
	Uploader S3Uploader // Use interface for testability
	Svc      S3API
	logger   *zap.Logger
}

// S3API defines the subset of s3.S3 methods used by S3Storage (for testability)
type S3API interface {
	ListObjectsV2Pages(input *s3.ListObjectsV2Input, fn func(*s3.ListObjectsV2Output, bool) bool) error
	GetObject(input *s3.GetObjectInput) (*s3.GetObjectOutput, error)
}

type S3Config struct {
	Bucket string
	Region string
}

func NewS3Storage(cfg S3Config, logger *zap.Logger) Storage {
	sess := session.Must(session.NewSession(&aws.Config{Region: aws.String(cfg.Region)}))
	uploader := s3manager.NewUploader(sess)
	svc := s3.New(sess)
	return &S3Storage{bucket: cfg.Bucket, Uploader: uploader, Svc: svc, logger: logger}
}

func (s *S3Storage) Save(ctx context.Context, records []Record) ([]Record, error) {
	data, err := json.Marshal(records)
	if err != nil {
		return records, err
	}
	key := fmt.Sprintf("ingest/%d.json", time.Now().UnixNano())
	_, err = s.Uploader.UploadWithContext(ctx, &s3manager.UploadInput{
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

// ReadAll reads all ingested records from S3 under the "ingest/" prefix
func (s *S3Storage) ReadAll() ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := s.Svc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String("ingest/"),
	}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
		for _, obj := range page.Contents {
			out, err := s.Svc.GetObject(&s3.GetObjectInput{
				Bucket: aws.String(s.bucket),
				Key:    obj.Key,
			})
			if err != nil {
				s.logger.Error("failed to get object", zap.Error(err))
				continue
			}
			defer out.Body.Close()

			bodyBytes, err := io.ReadAll(out.Body)
			if err != nil {
				s.logger.Error("failed to read object body", zap.Error(err))
				continue
			}

			// Try to decode as array of records
			var arr []map[string]interface{}
			if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&arr); err == nil {
				results = append(results, arr...)
				continue
			}
			// Fallback: try as single record
			var m map[string]interface{}
			if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&m); err == nil {
				results = append(results, m)
			}
		}
		return true
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

type S3Uploader interface {
	UploadWithContext(ctx aws.Context, input *s3manager.UploadInput, opts ...func(*s3manager.Uploader)) (*s3manager.UploadOutput, error)
}

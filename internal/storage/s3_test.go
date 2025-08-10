package storage_test

import (
    "context"
    "errors"
    "testing"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3/s3manager"
    "github.com/yourusername/ingestor/internal/storage"
    "go.uber.org/zap"
)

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
    s := &storage.S3Storage{bucket: "test-bucket", uploader: uploader, logger: zap.NewNop()}
    ctx := context.Background()
    recs := []storage.Record{{"foo": "bar"}}
    failed, err := s.Save(ctx, recs)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if len(failed) != 0 {
        t.Errorf("expected no failed records, got %d", len(failed))
    }
}

func TestS3Storage_Failure(t *testing.T) {
    uploader := &fakeUploader{fail: true}
    s := &storage.S3Storage{bucket: "test-bucket", uploader: uploader, logger: zap.NewNop()}
    ctx := context.Background()
    recs := []storage.Record{{"foo": "bar"}}
    failed, err := s.Save(ctx, recs)
    if err == nil {
        t.Fatal("expected error")
    }
    if len(failed) != len(recs) {
        t.Errorf("expected all records to fail, got %d", len(failed))
    }
}
package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"

	storage "github.com/LokeshBoran/ingestion-service/internal/storage"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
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

func newTestS3Storage(uploader storage.S3Uploader, logger *zap.Logger) *storage.S3Storage {
	s := storage.NewS3Storage(storage.S3Config{Bucket: "test-bucket", Region: "us-east-1"}, logger).(*storage.S3Storage)
	s.Uploader = uploader // Now this works because Uploader is an interface
	return s
}

func TestS3Storage_Success(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	s := newTestS3Storage(uploader, zap.NewNop())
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
	s := newTestS3Storage(uploader, zap.NewNop())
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

func TestS3Storage_Save_Empty(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	s := newTestS3Storage(uploader, zap.NewNop())
	ctx := context.Background()
	recs := []storage.Record{}
	failed, err := s.Save(ctx, recs)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(failed) != 0 {
		t.Errorf("expected no failed records, got %d", len(failed))
	}
}

func TestS3Storage_ReadAll_Error(t *testing.T) {
	s := storage.NewS3Storage(storage.S3Config{Bucket: "fake", Region: "us-east-1"}, zap.NewNop())
	_, err := s.ReadAll()
	if err == nil {
		t.Error("expected error for fake S3")
	}
}

func ExampleNewS3Storage() {
	store := storage.NewS3Storage(storage.S3Config{Bucket: "test", Region: "us-east-1"}, zap.NewNop())
	_ = store // use the store
}

// --- Additional tests for S3Storage.ReadAll ---
type fakeS3Client struct {
	listErr     error
	getErr      error
	readErr     error
	objects     []*FakeS3Object
	decodeAsArr bool
	decodeAsMap bool
	invalidJSON bool
}

type fakeReadCloser struct {
	data []byte
	err  error
	read int
}

func (f *fakeReadCloser) Read(p []byte) (int, error) {
	if f.read > 0 {
		return 0, io.EOF
	}
	f.read++
	copy(p, f.data)
	if f.err != nil {
		return len(f.data), f.err
	}
	return len(f.data), io.EOF
}
func (f *fakeReadCloser) Close() error { return nil }

// FakeS3Object is a helper for test object data
type FakeS3Object struct {
	Key  string
	Data []byte
}

// Implement minimal methods needed for ReadAll
type fakeS3API struct {
	fakeS3Client *fakeS3Client
}

func (f *fakeS3API) ListObjectsV2Pages(input *s3.ListObjectsV2Input, fn func(*s3.ListObjectsV2Output, bool) bool) error {
	if f.fakeS3Client.listErr != nil {
		return f.fakeS3Client.listErr
	}
	var contents []*s3.Object
	for _, obj := range f.fakeS3Client.objects {
		contents = append(contents, &s3.Object{Key: aws.String(obj.Key)})
	}
	out := &s3.ListObjectsV2Output{Contents: contents}
	fn(out, true)
	return nil
}

func (f *fakeS3API) GetObject(input *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
	if f.fakeS3Client.getErr != nil {
		return nil, f.fakeS3Client.getErr
	}
	for _, obj := range f.fakeS3Client.objects {
		if aws.StringValue(input.Key) == obj.Key {
			rc := &fakeReadCloser{data: obj.Data, err: f.fakeS3Client.readErr}
			return &s3.GetObjectOutput{Body: rc}, nil
		}
	}
	return nil, errors.New("not found")
}

// Patch S3Storage to allow injecting fake svc
func newTestS3StorageWithSvc(uploader storage.S3Uploader, svc storage.S3API, logger *zap.Logger) *storage.S3Storage {
	s := storage.NewS3Storage(storage.S3Config{Bucket: "test-bucket", Region: "us-east-1"}, logger).(*storage.S3Storage)
	s.Uploader = uploader
	s.Svc = svc
	return s
}

func TestS3Storage_ReadAll_ListObjectsError(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	fake := &fakeS3Client{listErr: errors.New("list error")}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	_, err := s.ReadAll()
	if err == nil || err.Error() != "list error" {
		t.Errorf("expected list error, got %v", err)
	}
}

func TestS3Storage_ReadAll_GetObjectError(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	fake := &fakeS3Client{
		objects: []*FakeS3Object{{Key: "ingest/1.json", Data: []byte(`[]`)}},
		getErr:  errors.New("get error"),
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	_, err := s.ReadAll()
	if err != nil {
		t.Errorf("should not return error, got %v", err)
	}
}

func TestS3Storage_ReadAll_ReadBodyError(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	fake := &fakeS3Client{
		objects: []*FakeS3Object{{Key: "ingest/1.json", Data: []byte(`[]`)}},
		readErr: errors.New("read error"),
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	_, err := s.ReadAll()
	if err != nil {
		t.Errorf("should not return error, got %v", err)
	}
}

func TestS3Storage_ReadAll_DecodeArray(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	arr := []map[string]interface{}{{"foo": "bar"}, {"baz": 1}}
	data, _ := json.Marshal(arr)
	fake := &fakeS3Client{
		objects: []*FakeS3Object{{Key: "ingest/1.json", Data: data}},
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	out, err := s.ReadAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Errorf("expected 2 records, got %d", len(out))
	}
}

func TestS3Storage_ReadAll_DecodeMap(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	m := map[string]interface{}{"foo": "bar"}
	data, _ := json.Marshal(m)
	fake := &fakeS3Client{
		objects: []*FakeS3Object{{Key: "ingest/2.json", Data: data}},
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	out, err := s.ReadAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 1 || out[0]["foo"] != "bar" {
		t.Errorf("expected map record, got %v", out)
	}
}

func TestS3Storage_ReadAll_InvalidJSON(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	fake := &fakeS3Client{
		objects: []*FakeS3Object{{Key: "ingest/3.json", Data: []byte(`notjson`)}},
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	out, err := s.ReadAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("expected 0 records, got %d", len(out))
	}
}

func TestS3Storage_ReadAll_MultipleObjects(t *testing.T) {
	uploader := &fakeUploader{fail: false}
	arr := []map[string]interface{}{{"foo": "bar"}}
	data1, _ := json.Marshal(arr)
	m := map[string]interface{}{"baz": 1}
	data2, _ := json.Marshal(m)
	fake := &fakeS3Client{
		objects: []*FakeS3Object{
			{Key: "ingest/1.json", Data: data1},
			{Key: "ingest/2.json", Data: data2},
		},
	}
	svc := &fakeS3API{fakeS3Client: fake}
	s := newTestS3StorageWithSvc(uploader, svc, zap.NewNop())
	out, err := s.ReadAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Errorf("expected 2 records, got %d", len(out))
	}
}

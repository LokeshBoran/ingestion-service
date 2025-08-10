set -a
source .env
set +a
go run ./cmd/ingestor --mode=local
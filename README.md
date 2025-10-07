# Booking Service (Go + gRPC + Postgres + Redis)

## Quickstart

1. Install protoc plugins:
   - `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`
   - `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`
   - `go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest`

2. Generate code:
   - `make proto`

3. Prepare DB:
   - Start Postgres/Redis (compose will come next)
   - Apply migrations in `migrations/`

4. Run server:
   - `go run ./cmd/server`

## Structure
- `api/booking.proto` gRPC contract
- `migrations/` database schema
- `cmd/server/` entry point
- `internal/` business logic (to be added)

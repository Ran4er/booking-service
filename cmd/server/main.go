package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"google.golang.org/grpc"

	bookingv1 "github.com/Ran4er/booking-service/api/booking/v1"
	"github.com/Ran4er/booking-service/internal/handler"
	"github.com/Ran4er/booking-service/internal/redislock"
	"github.com/Ran4er/booking-service/internal/repo"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ctx := context.Background()

	dbURL := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bookings?sslmode=disable")
	rdbAddr := getenv("REDIS_ADDR", "localhost:6379")
	listen := getenv("GRPC_ADDR", ":50051")

	repoPg, err := repo.NewPostgres(ctx, dbURL)
	if err != nil {
		log.Fatalf("postgres init: %v", err)
	}
	defer repoPg.Close()

	rdb := redis.NewClient(&redis.Options{Addr: rdbAddr, DialTimeout: 3 * time.Second})
	locker := redislock.NewLocker(rdb)

	lis, err := net.Listen("tcp", listen)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	bookingHandler := handler.NewBookingHandler(repoPg, locker, rdb)
	bookingv1.RegisterBookingServiceServer(s, bookingHandler)

	log.Printf("gRPC server listening on %s", listen)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

package handler

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	bookingv1 "github.com/you/booking-service/api/booking/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/you/booking-service/internal/redislock"
	"github.com/you/booking-service/internal/repo"
)

type BookingHandler struct {
	bookingv1.UnimplementedBookingServiceServer
	repo   *repo.PostgresRepo
	locker *redislock.Locker
	redis  *redis.Client
}

func NewBookingHandler(repo *repo.PostgresRepo, locker *redislock.Locker, rdb *redis.Client) *BookingHandler {
	return &BookingHandler{repo: repo, locker: locker, redis: rdb}
}

func (h *BookingHandler) CreateBooking(ctx context.Context, req *bookingv1.CreateBookingRequest) (*bookingv1.CreateBookingResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "empty request")
	}

	if req.IdempotencyKey != "" {
		if val, _ := h.redis.Get(ctx, "idem:"+req.IdempotencyKey).Result(); val != "" {
			b, err := h.repo.GetBooking(ctx, val)
			if err == nil {
				return &bookingv1.CreateBookingResponse{Booking: toProto(b), Created: false}, nil
			}
		}
	}

	start := req.StartTime.AsTime().UTC()
	end := req.EndTime.AsTime().UTC()
	key := "lock:service:" + req.ServiceId + ":slot:" + start.Format(time.RFC3339)
	lock, err := h.locker.Obtain(ctx, key, 5*time.Second)
	if err != nil {
		return nil, status.Errorf(codes.ResourceExhausted, "cannot obtain lock: %v", err)
	}
	defer lock.Release(ctx)

	conflict, err := h.repo.FindConflicts(ctx, req.ServiceId, start, end)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "find conflicts: %v", err)
	}
	if conflict {
		return nil, status.Error(codes.AlreadyExists, "time slot busy")
	}

	id, err := h.repo.CreateBooking(ctx, req.UserId, req.ServiceId, start, end, req.Timezone, req.Metadata)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create booking: %v", err)
	}

	if req.IdempotencyKey != "" {
		_ = h.redis.Set(ctx, "idem:"+req.IdempotencyKey, id, 24*time.Hour).Err()
	}

	b, err := h.repo.GetBooking(ctx, id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "load created booking: %v", err)
	}
	return &bookingv1.CreateBookingResponse{Booking: toProto(b), Created: true}, nil
}

func (h *BookingHandler) CancelBooking(ctx context.Context, req *bookingv1.CancelBookingRequest) (*bookingv1.CancelBookingResponse, error) {
	if req == nil || req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	b, err := h.repo.GetBooking(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "get booking: %v", err)
	}

	loc, err := time.LoadLocation(b.Timezone)
	if err != nil {
		loc = time.UTC
	}
	nowLocal := time.Now().In(loc)
	startLocal := b.StartTime.In(loc)
	if startLocal.Sub(nowLocal) < 2*time.Hour {
		return nil, status.Error(codes.FailedPrecondition, "too late to cancel")
	}

	ok, err := h.repo.UpdateStatusIfVersion(ctx, b.ID, "cancelled", b.Version)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update status: %v", err)
	}
	if !ok {
		return nil, status.Error(codes.Aborted, "version conflict")
	}
	b.Status = "cancelled"
	return &bookingv1.CancelBookingResponse{Booking: toProto(b)}, nil
}

func toProto(b *repo.BookingRow) *bookingv1.Booking {
	return &bookingv1.Booking{
		Id:           b.ID,
		UserId:       b.UserID,
		ServiceId:    b.ServiceID,
		StartTime:    timestamppb.New(b.StartTime),
		EndTime:      timestamppb.New(b.EndTime),
		Timezone:     b.Timezone,
		Status:       b.Status,
		MetadataJson: string(b.Metadata),
		CreatedAt:    timestamppb.New(b.CreatedAt),
		UpdatedAt:    timestamppb.New(b.UpdatedAt),
	}
}

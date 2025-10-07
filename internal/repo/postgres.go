package repo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

type BookingRow struct {
	ID        string
	UserID    string
	ServiceID string
	StartTime time.Time
	EndTime   time.Time
	Timezone  string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int32
	Metadata  []byte
}

func NewPostgres(ctx context.Context, dsn string) (*PostgresRepo, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &PostgresRepo{pool: pool}, nil
}

func (r *PostgresRepo) Close() {
	if r.pool != nil {
		r.pool.Close()
	}
}

func (r *PostgresRepo) FindConflicts(ctx context.Context, serviceID string, start, end time.Time) (bool, error) {
	const q = `
		SELECT count(1) FROM bookings
		WHERE service_id = $1 AND status = 'scheduled'
		  AND start_time < $3 AND end_time > $2
	`
	var cnt int64
	err := r.pool.QueryRow(ctx, q, serviceID, start, end).Scan(&cnt)
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (r *PostgresRepo) CreateBooking(ctx context.Context, userID, serviceID string, start, end time.Time, tz string, metadataJSON string) (string, error) {
	const q = `
		INSERT INTO bookings (user_id, service_id, start_time, end_time, timezone, metadata)
		VALUES ($1,$2,$3,$4,$5, COALESCE($6::jsonb, '{}'::jsonb))
		RETURNING id
	`
	var id string
	err := r.pool.QueryRow(ctx, q, userID, serviceID, start, end, tz, metadataJSON).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *PostgresRepo) GetBooking(ctx context.Context, id string) (*BookingRow, error) {
	const q = `
		SELECT id, user_id, service_id, start_time, end_time, timezone, status, created_at, updated_at, version, metadata
		FROM bookings WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, q, id)
	var b BookingRow
	err := row.Scan(
		&b.ID, &b.UserID, &b.ServiceID, &b.StartTime, &b.EndTime, &b.Timezone, &b.Status, &b.CreatedAt, &b.UpdatedAt, &b.Version, &b.Metadata,
	)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *PostgresRepo) UpdateStatusIfVersion(ctx context.Context, id string, newStatus string, version int32) (bool, error) {
	const q = `
		UPDATE bookings SET status = $2, version = version + 1, updated_at = now()
		WHERE id = $1 AND version = $3
	`
	ct, err := r.pool.Exec(ctx, q, id, newStatus, version)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

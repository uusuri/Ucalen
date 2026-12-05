package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/uusuri/Ucalen/backend/subscriptions/internal/domain"
)

type PostgresSubscriptionRepository struct {
	pool *pgxpool.Pool
}

//ID           uint - auto generated
//UserID       int
//Name         string
//CreatedAt    time.Time - auto generated
//UpdatedAt    time.Time
//DeletedAt    time.Time
//DisplayUntil time.Time
//RepeatInDays uint
//IsEndless    bool

// TODO: Implement validations

func (r *PostgresSubscriptionRepository) Store(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	subscription := r.pool.QueryRow(ctx, "INSERT INTO subscriptions (user_id, name, updated_at, deleted_at, display_until,"+
		"repeat_in_days, is_endless) values ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at",
		s.UserID, s.Name, s.UpdatedAt, s.DeletedAt, s.DisplayUntil, s.RepeatInDays, s.IsEndless)

	err := subscription.Scan(&s.ID, &s.CreatedAt)

	if err != nil {
		return domain.Subscription{}, err
	}

	return s, nil
}

func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id uint) (domain.Subscription, error) {
	subscription := r.pool.QueryRow(ctx, "SELECT id, user_id, name, created_at, updated_at, deleted_at, display_until,"+
		"repeat_in_days, is_endless FROM subscriptions WHERE id = $1", id)

	var result domain.Subscription

	err := subscription.Scan(&result.ID,
		&result.UserID,
		&result.Name,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.DeletedAt,
		&result.DisplayUntil,
		&result.RepeatInDays,
		&result.IsEndless)

	if err != nil {
		return domain.Subscription{}, err
	}

	return result, nil
}

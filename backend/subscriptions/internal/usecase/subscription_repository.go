package usecase

import (
	"context"

	"github.com/uusuri/Ucalen/backend/subscriptions/internal/domain"
)

type SubscriptionRepository interface {
	Store(context.Context, domain.Subscription) (domain.Subscription, error)
	GetByID(context.Context, uint) (domain.Subscription, error)
}

package service

import (
	"context"
	"time"

	"github/CRUD/internal/models"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, s *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	Update(ctx context.Context, s *models.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter models.SubscriptionFilter) ([]models.Subscription, error)
	GetTotalPrice(ctx context.Context, userID uuid.UUID, serviceName string, start, end time.Time) (int, error)
}

type Subscription struct {
	repo SubscriptionRepository
}

func NewSubscription(repo SubscriptionRepository) *Subscription {
	return &Subscription{
		repo: repo,
	}
}

func (s *Subscription) Create(ctx context.Context, sub *models.Subscription) error {
	return s.repo.Create(ctx, sub)
}

func (s *Subscription) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Subscription) Update(ctx context.Context, sub *models.Subscription) error {
	return s.repo.Update(ctx, sub)
}

func (s *Subscription) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Subscription) List(ctx context.Context, filter models.SubscriptionFilter) ([]models.Subscription, error) {
	return s.repo.List(ctx, filter)
}

func (s *Subscription) GetTotalPrice(ctx context.Context, userID uuid.UUID, serviceName string, start, end time.Time) (int, error) {
	return s.repo.GetTotalPrice(ctx, userID, serviceName, start, end)
}

package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"webhook-dispatcher/internal/model"
	"webhook-dispatcher/internal/repository"
)

var (
	ErrInvalidEventType = errors.New("event_type is required")
	ErrInvalidTargetURL = errors.New("target_url must be an absolute http(s) URL")
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// ValidateSubscription is a pure function on purpose: it's the part of this
// service worth unit testing without spinning up a database.
func ValidateSubscription(eventType, targetURL string) error {
	if strings.TrimSpace(eventType) == "" {
		return ErrInvalidEventType
	}
	u, err := url.ParseRequestURI(targetURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ErrInvalidTargetURL
	}
	return nil
}

func (s *SubscriptionService) Create(ctx context.Context, eventType, targetURL string) (*model.Subscription, error) {
	if err := ValidateSubscription(eventType, targetURL); err != nil {
		return nil, err
	}
	sub := &model.Subscription{EventType: strings.TrimSpace(eventType), TargetURL: targetURL}
	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *SubscriptionService) List(ctx context.Context) ([]model.Subscription, error) {
	return s.repo.List(ctx)
}

func (s *SubscriptionService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

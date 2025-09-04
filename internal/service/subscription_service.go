package service

import (
	"context"
	"fmt"
	"log"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

type SubscriptionService interface {
	CreateSubscription(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error)
	GetSubscription(ctx context.Context, id int) (*model.Subscription, error)
	GetUserSubscriptions(ctx context.Context, userID uuid.UUID) ([]*model.Subscription, error)
	UpdateSubscription(ctx context.Context, id int, req *model.UpdateSubscriptionRequest) (*model.Subscription, error)
	DeleteSubscription(ctx context.Context, id int) error
	ListSubscriptions(ctx context.Context, limit, offset int) ([]*model.Subscription, error)
	CalculateTotalCost(ctx context.Context, req *model.TotalCostRequest) (*model.TotalCostResponse, error)
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) CreateSubscription(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %w", err)
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsedEndDate, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date format: %w", err)
		}
		endDate = &parsedEndDate
	}

	subscription := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, subscription); err != nil {
		return nil, err
	}

	log.Printf("Created subscription for user %s: %s, price: %d", req.UserID, req.ServiceName, req.Price)
	return subscription, nil
}

func (s *subscriptionService) GetSubscription(ctx context.Context, id int) (*model.Subscription, error) {
	subscription, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("Error getting subscription %d: %v", id, err)
		return nil, err
	}

	log.Printf("Retrieved subscription %d", id)
	return subscription, nil
}

func (s *subscriptionService) GetUserSubscriptions(ctx context.Context, userID uuid.UUID) ([]*model.Subscription, error) {
	subscriptions, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		log.Printf("Error getting subscriptions for user %s: %v", userID, err)
		return nil, err
	}

	log.Printf("Retrieved %d subscriptions for user %s", len(subscriptions), userID)
	return subscriptions, nil
}

func (s *subscriptionService) UpdateSubscription(ctx context.Context, id int, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.EndDate != nil {
		parsedEndDate, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date format: %w", err)
		}
		existing.EndDate = &parsedEndDate
	}

	if err := s.repo.Update(ctx, id, existing); err != nil {
		log.Printf("Error updating subscription %d: %v", id, err)
		return nil, err
	}

	log.Printf("Updated subscription %d", id)
	return existing, nil
}

func (s *subscriptionService) DeleteSubscription(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		log.Printf("Error deleting subscription %d: %v", id, err)
		return err
	}

	log.Printf("Deleted subscription %d", id)
	return nil
}

func (s *subscriptionService) ListSubscriptions(ctx context.Context, limit, offset int) ([]*model.Subscription, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	subscriptions, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		log.Printf("Error listing subscriptions: %v", err)
		return nil, err
	}

	log.Printf("Listed %d subscriptions", len(subscriptions))
	return subscriptions, nil
}

func (s *subscriptionService) CalculateTotalCost(ctx context.Context, req *model.TotalCostRequest) (*model.TotalCostResponse, error) {
	startDate, err := parseMonthYear(req.StartPeriod)
	if err != nil {
		return nil, fmt.Errorf("invalid start period format: %w", err)
	}

	endDate, err := parseMonthYear(req.EndPeriod)
	if err != nil {
		return nil, fmt.Errorf("invalid end period format: %w", err)
	}

	endDate = time.Date(endDate.Year(), endDate.Month()+1, 0, 0, 0, 0, 0, time.UTC)

	totalCost, count, err := s.repo.CalculateTotalCost(ctx, startDate, endDate, req.UserID, req.ServiceName)
	if err != nil {
		log.Printf("Error calculating total cost: %v", err)
		return nil, err
	}

	log.Printf("Calculated total cost %d for %d subscriptions in period %s - %s",
		totalCost, count, req.StartPeriod, req.EndPeriod)

	return &model.TotalCostResponse{
		TotalCost: totalCost,
		Count:     count,
	}, nil
}

func parseMonthYear(dateStr string) (time.Time, error) {
	if len(dateStr) != 7 || dateStr[2] != '-' {
		return time.Time{}, fmt.Errorf("date must be in MM-YYYY format")
	}

	month := dateStr[0:2]
	year := dateStr[3:7]

	return time.Parse("01-2006", fmt.Sprintf("%s-%s", month, year))
}

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"subscription-service/internal/model"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id int) (*model.Subscription, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Subscription, error)
	Update(ctx context.Context, id int, sub *model.Subscription) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, limit, offset int) ([]*model.Subscription, error)
	CalculateTotalCost(ctx context.Context, startDate, endDate time.Time, userID *uuid.UUID, serviceName *string) (int, int, error)
}

type subscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
	).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)

	if err != nil {
		log.Printf("Error creating subscription: %v", err)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	log.Printf("Created subscription with ID: %d", sub.ID)
	return nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id int) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1
	`

	var sub model.Subscription
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("subscription not found")
		}
		log.Printf("Error getting subscription by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &sub, nil
}

func (r *subscriptionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE user_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		log.Printf("Error getting subscriptions for user %s: %v", userID, err)
		return nil, fmt.Errorf("failed to get subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []*model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(
			&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, &sub)
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, id int, sub *model.Subscription) error {
	query := `
		UPDATE subscriptions 
		SET service_name = $1, price = $2, end_date = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		sub.ServiceName, sub.Price, sub.EndDate, id,
	).Scan(&sub.UpdatedAt)

	if err != nil {
		log.Printf("Error updating subscription %d: %v", id, err)
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	log.Printf("Updated subscription with ID: %d", id)
	return nil
}

func (r *subscriptionRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		log.Printf("Error deleting subscription %d: %v", id, err)
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	log.Printf("Deleted subscription with ID: %d", id)
	return nil
}

func (r *subscriptionRepository) List(ctx context.Context, limit, offset int) ([]*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		log.Printf("Error listing subscriptions: %v", err)
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []*model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(
			&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, &sub)
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) CalculateTotalCost(ctx context.Context, startDate, endDate time.Time, userID *uuid.UUID, serviceName *string) (int, int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0), COUNT(*)
		FROM subscriptions 
		WHERE start_date <= $2 AND (end_date IS NULL OR end_date >= $1)
	`

	args := []interface{}{startDate, endDate}
	paramCount := 2

	if userID != nil {
		paramCount++
		query += fmt.Sprintf(" AND user_id = $%d", paramCount)
		args = append(args, *userID)
	}

	if serviceName != nil {
		paramCount++
		query += fmt.Sprintf(" AND service_name = $%d", paramCount)
		args = append(args, *serviceName)
	}

	var totalCost, count int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&totalCost, &count)
	if err != nil {
		log.Printf("Error calculating total cost: %v", err)
		return 0, 0, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	log.Printf("Calculated total cost: %d for %d subscriptions", totalCost, count)
	return totalCost, count, nil
}

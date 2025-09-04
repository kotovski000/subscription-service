package model

import (
	"time"

	"github.com/google/uuid"
)

// Subscription представляет модель подписки
// @Description Информация о подписке пользователя
type Subscription struct {
	ID          int        `json:"id"`
	ServiceName string     `json:"service_name" validate:"required"`
	Price       int        `json:"price" validate:"required,min=1"`
	UserID      uuid.UUID  `json:"user_id" validate:"required"`
	StartDate   time.Time  `json:"start_date" validate:"required"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateSubscriptionRequest запрос на создание подписки
// @Description Запрос на создание новой подписки
type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" example:"Yandex Plus" validate:"required"`
	Price       int       `json:"price" example:"400" validate:"required,min=1"`
	UserID      uuid.UUID `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba" validate:"required"`
	StartDate   string    `json:"start_date" example:"07-2025" validate:"required"`
	EndDate     *string   `json:"end_date,omitempty" example:"12-2025"`
}

// UpdateSubscriptionRequest запрос на обновление подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" example:"Yandex Plus Premium"`
	Price       *int    `json:"price,omitempty" example:"500" validate:"omitempty,min=1"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

// SubscriptionResponse ответ с данными подписки
type SubscriptionResponse struct {
	ID          int        `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TotalCostRequest запрос для подсчета суммарной стоимости
type TotalCostRequest struct {
	StartPeriod string     `json:"start_period" example:"01-2024" validate:"required"`
	EndPeriod   string     `json:"end_period" example:"12-2024" validate:"required"`
	UserID      *uuid.UUID `json:"user_id,omitempty" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	ServiceName *string    `json:"service_name,omitempty" example:"Yandex Plus"`
}

// TotalCostResponse ответ с суммарной стоимостью
type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
	Count     int `json:"count"`
}

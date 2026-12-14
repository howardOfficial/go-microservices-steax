package domain

import (
	"context"
	"errors"
	"time"
)

// Типы уведомлений.
const (
	TypePurchase     = "purchase"
	TypeModeration   = "moderation"
	TypeBan          = "ban"
	TypeFriendRequest = "friend_request"
	TypeSystem       = "system"
)

var ErrNotFound = errors.New("notification not found")

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Notification — уведомление пользователя.
type Notification struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"`
	Message    string    `json:"message"`
	TargetType string    `json:"target_type,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateNotificationRequest — payload POST /internal/notifications.
type CreateNotificationRequest struct {
	UserID     string `json:"user_id"`
	Type       string `json:"type"`
	Message    string `json:"message"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

// Event — универсальная схема событий RabbitMQ-шины Steax.
type Event struct {
	Type         string    `json:"type"`
	OrderID      string    `json:"order_id,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	TargetUserID string    `json:"target_user_id,omitempty"`
	GameID       string    `json:"game_id,omitempty"`
	GameTitle    string    `json:"game_title,omitempty"`
	DeveloperID  string    `json:"developer_id,omitempty"`
	Decision     string    `json:"decision,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	PriceCents   int64     `json:"price_cents,omitempty"`
	TS           time.Time `json:"ts"`
}

// NotificationRepository абстрагирует персистентность уведомлений.
type NotificationRepository interface {
	Create(ctx context.Context, n *Notification) error
	ListByUser(ctx context.Context, userID string) ([]*Notification, error)
	MarkRead(ctx context.Context, userID, id string) error
}

// NotificationUsecase — бизнес-логика уведомлений.
type NotificationUsecase interface {
	Create(ctx context.Context, req CreateNotificationRequest) (*Notification, error)
	List(ctx context.Context, userID string) ([]*Notification, error)
	MarkRead(ctx context.Context, userID, id string) error
	// OnEvent превращает событие шины в уведомление (consumer).
	OnEvent(ctx context.Context, ev Event) error
}

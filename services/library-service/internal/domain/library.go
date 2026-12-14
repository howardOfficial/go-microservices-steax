package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrGameNotOwned = errors.New("game not in library")
	ErrInvalidTime  = errors.New("invalid playtime")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Entry — игра в библиотеке пользователя вместе со временем в игре.
type Entry struct {
	UserID          string    `json:"user_id"`
	GameID          string    `json:"game_id"`
	GameTitle       string    `json:"game_title"`
	GrantedAt       time.Time `json:"granted_at"`
	PlaytimeSeconds int64     `json:"playtime_seconds"`
}

// PlaytimeRequest — payload POST /library/{game_id}/playtime.
type PlaytimeRequest struct {
	Seconds int64 `json:"seconds"`
}

// Playtime — учёт времени в игре.
type Playtime struct {
	GameID          string `json:"game_id"`
	PlaytimeSeconds int64  `json:"playtime_seconds"`
}

// PurchaseEvent — копия события game.purchased (общая RabbitMQ-шина).
type PurchaseEvent struct {
	Type        string    `json:"type"`
	OrderID     string    `json:"order_id"`
	UserID      string    `json:"user_id"`
	GameID      string    `json:"game_id"`
	GameTitle   string    `json:"game_title"`
	DeveloperID string    `json:"developer_id"`
	PriceCents  int64     `json:"price_cents"`
	TS          time.Time `json:"ts"`
}

// LibraryRepository абстрагирует персистентность библиотеки.
type LibraryRepository interface {
	Grant(ctx context.Context, userID, gameID, gameTitle string) error
	ListByUser(ctx context.Context, userID string) ([]*Entry, error)
	GetEntry(ctx context.Context, userID, gameID string) (*Entry, error)
	AddPlaytime(ctx context.Context, userID, gameID string, seconds int64) (int64, error)
}

// LibraryUsecase — бизнес-логика библиотеки и времени в игре.
type LibraryUsecase interface {
	List(ctx context.Context, userID string) ([]*Entry, error)
	Get(ctx context.Context, userID, gameID string) (*Entry, error)
	AddPlaytime(ctx context.Context, userID, gameID string, req PlaytimeRequest) (*Playtime, error)
	GetPlaytime(ctx context.Context, userID, gameID string) (*Playtime, error)
	// OnGamePurchased выдаёт игру покупателю (consumer game.purchased).
	OnGamePurchased(ctx context.Context, ev PurchaseEvent) error
}

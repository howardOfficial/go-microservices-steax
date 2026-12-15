package domain

import (
	"context"
	"errors"
	"time"
)

// Статусы игры в цикле модерации.
const (
	StatusDraft    = "draft"
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// Решения модератора.
const (
	ActionApprove = "approve"
	ActionReject  = "reject"
)

var (
	ErrGameNotFound   = errors.New("game not found")
	ErrForbidden      = errors.New("forbidden")
	ErrInvalidStatus  = errors.New("invalid status transition")
	ErrGameNotPending = errors.New("game is not pending moderation")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Game — карточка игры в витрине Steax.
type Game struct {
	ID                string    `json:"id"`
	DeveloperID       string    `json:"developer_id"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	Genre             string    `json:"genre"`
	PriceCents        int64     `json:"price_cents"`
	Status            string    `json:"status"`
	ModerationComment string    `json:"moderation_comment,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Build — сборка игры, загруженная разработчиком.
type Build struct {
	ID        string    `json:"id"`
	GameID    string    `json:"game_id"`
	Version   string    `json:"version"`
	Changelog string    `json:"changelog"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateGameRequest — payload POST /games (developer).
type CreateGameRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Genre       string `json:"genre"`
	PriceCents  int64  `json:"price_cents"`
}

// CreateBuildRequest — payload POST /games/{id}/builds (developer).
type CreateBuildRequest struct {
	Version   string `json:"version"`
	Changelog string `json:"changelog"`
	URL       string `json:"url"`
}

// ModerationRequest — payload POST /games/{id}/moderation (moderator).
type ModerationRequest struct {
	Action  string `json:"action"` // approve | reject
	Comment string `json:"comment"`
}

// GameRepository абстрагирует персистентность каталога.
type GameRepository interface {
	Create(ctx context.Context, g *Game) error
	GetByID(ctx context.Context, id string) (*Game, error)
	ListPublished(ctx context.Context) ([]*Game, error)
	ListByDeveloper(ctx context.Context, developerID string) ([]*Game, error)
	ListPending(ctx context.Context) ([]*Game, error)
	UpdateStatus(ctx context.Context, id, status, comment string) error
	CreateBuild(ctx context.Context, b *Build) error
	ListBuilds(ctx context.Context, gameID string) ([]*Build, error)
}

// GameCache — Redis-кэш витрины (список одобренных игр).
type GameCache interface {
	GetPublished(ctx context.Context) ([]*Game, bool)
	SetPublished(ctx context.Context, games []*Game)
	Invalidate(ctx context.Context)
}

// ModerationEvent — событие game.moderated для RabbitMQ.
type ModerationEvent struct {
	GameID      string    `json:"game_id"`
	DeveloperID string    `json:"developer_id"`
	Title       string    `json:"title"`
	Decision    string    `json:"decision"` // approved | rejected
	TS          time.Time `json:"ts"`
}

// Events публикует события каталога в брокер.
type Events interface {
	GameModerated(ctx context.Context, ev ModerationEvent) error
}

// GameUsecase — бизнес-логика витрины, сборок и модерации.
type GameUsecase interface {
	Create(ctx context.Context, developerID string, req CreateGameRequest) (*Game, error)
	Submit(ctx context.Context, developerID, gameID string) (*Game, error)
	Get(ctx context.Context, id string) (*Game, error)
	ListPublished(ctx context.Context) ([]*Game, error)
	ListByDeveloper(ctx context.Context, developerID string) ([]*Game, error)
	ListPending(ctx context.Context) ([]*Game, error)
	Moderate(ctx context.Context, gameID string, req ModerationRequest) (*Game, error)
	AddBuild(ctx context.Context, developerID, gameID string, req CreateBuildRequest) (*Build, error)
	ListBuilds(ctx context.Context, gameID string) ([]*Build, error)
}

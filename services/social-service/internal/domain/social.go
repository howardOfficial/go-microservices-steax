package domain

import (
	"context"
	"errors"
	"time"
)

// Статусы заявки в друзья.
const (
	RequestPending  = "pending"
	RequestAccepted = "accepted"
	RequestRejected = "rejected"
)

// Действия по репорту.
const (
	ActionDismiss      = "dismiss"
	ActionDeleteReview = "delete_review"
	ActionBanUser      = "ban_user"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrForbidden        = errors.New("forbidden")
	ErrAlreadyFriends   = errors.New("already friends")
	ErrRequestExists    = errors.New("friend request already exists")
	ErrReviewExists     = errors.New("review already exists")
	ErrReportResolved   = errors.New("report already resolved")
	ErrInvalidInput     = errors.New("invalid input")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// FriendRequest — заявка в друзья.
type FriendRequest struct {
	ID         string    `json:"id"`
	FromUserID string    `json:"from_user_id"`
	ToUserID   string    `json:"to_user_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// Friend — принятая дружба.
type Friend struct {
	UserID    string    `json:"user_id"`
	FriendID  string    `json:"friend_id"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateFriendRequest — payload POST /friends/requests.
type CreateFriendRequest struct {
	ToUserID string `json:"to_user_id"`
}

// Review — отзыв игрока на игру.
type Review struct {
	ID        string    `json:"id"`
	GameID    string    `json:"game_id"`
	UserID    string    `json:"user_id"`
	Rating    int       `json:"rating"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateReviewRequest — payload POST /games/{id}/reviews.
type CreateReviewRequest struct {
	Rating int    `json:"rating"`
	Body   string `json:"body"`
}

// Report — жалоба на отзыв или пользователя.
type Report struct {
	ID         string     `json:"id"`
	ReporterID string     `json:"reporter_id"`
	TargetType string     `json:"target_type"` // review | user
	TargetID   string     `json:"target_id"`
	Reason     string     `json:"reason"`
	Status     string     `json:"status"` // open | resolved
	Resolution string     `json:"resolution,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// CreateReportRequest — payload POST /reports.
type CreateReportRequest struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Reason     string `json:"reason"`
}

// ResolveReportRequest — payload POST /reports/{id}/resolve (moderator).
type ResolveReportRequest struct {
	Action string `json:"action"` // dismiss | delete_review | ban_user
}

// Presence — онлайн-статус игрока (Redis).
type Presence struct {
	UserID string `json:"user_id"`
	Online bool   `json:"online"`
}

// PresenceStore абстрагирует Redis для онлайн-статусов.
type PresenceStore interface {
	Heartbeat(ctx context.Context, userID string) error
	IsOnline(ctx context.Context, userID string) (bool, error)
}

// SocialRepository абстрагирует персистентность соцсети.
type SocialRepository interface {
	CreateFriendRequest(ctx context.Context, req *FriendRequest) error
	GetFriendRequest(ctx context.Context, id string) (*FriendRequest, error)
	ListIncomingRequests(ctx context.Context, userID string) ([]*FriendRequest, error)
	UpdateRequestStatus(ctx context.Context, id, status string) error
	AddFriend(ctx context.Context, userID, friendID string) error
	ListFriends(ctx context.Context, userID string) ([]*Friend, error)
	AreFriends(ctx context.Context, userID, friendID string) (bool, error)
	RemoveFriend(ctx context.Context, userID, friendID string) error

	CreateReview(ctx context.Context, rev *Review) error
	GetReview(ctx context.Context, id string) (*Review, error)
	ListReviewsByGame(ctx context.Context, gameID string) ([]*Review, error)
	DeleteReview(ctx context.Context, id string) error

	CreateReport(ctx context.Context, rep *Report) error
	GetReport(ctx context.Context, id string) (*Report, error)
	ListOpenReports(ctx context.Context) ([]*Report, error)
	ResolveReport(ctx context.Context, id, resolution string) error
}

// SocialEvent — события соцсети для RabbitMQ.
type SocialEvent struct {
	Type         string    `json:"type"`
	UserID       string    `json:"user_id,omitempty"`
	TargetUserID string    `json:"target_user_id,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	TS           time.Time `json:"ts"`
}

// Events публикует события соцсети в брокер.
type Events interface {
	FriendRequested(ctx context.Context, fromUserID, toUserID string) error
	UserBanned(ctx context.Context, userID, reason string) error
}

// SocialUsecase — бизнес-логика друзей, статусов, отзывов и жалоб.
type SocialUsecase interface {
	// Друзья
	CreateFriendRequest(ctx context.Context, fromUserID string, req CreateFriendRequest) (*FriendRequest, error)
	ListIncoming(ctx context.Context, userID string) ([]*FriendRequest, error)
	RespondRequest(ctx context.Context, userID, requestID, status string) (*FriendRequest, error)
	ListFriends(ctx context.Context, userID string) ([]*Friend, error)
	RemoveFriend(ctx context.Context, userID, friendID string) error

	// Онлайн-статус
	Heartbeat(ctx context.Context, userID string) (*Presence, error)
	Presence(ctx context.Context, userID string) (*Presence, error)

	// Отзывы
	CreateReview(ctx context.Context, userID, gameID string, req CreateReviewRequest) (*Review, error)
	ListReviews(ctx context.Context, gameID string) ([]*Review, error)
	DeleteReview(ctx context.Context, userID, role, reviewID string) error

	// Репорты
	CreateReport(ctx context.Context, reporterID string, req CreateReportRequest) (*Report, error)
	ListOpenReports(ctx context.Context) ([]*Report, error)
	ResolveReport(ctx context.Context, reportID string, req ResolveReportRequest) (*Report, error)
}

package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/steax/notification-service/internal/domain"
)

type NotificationUsecase struct {
	repo domain.NotificationRepository
}

func NewNotificationUsecase(repo domain.NotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{repo: repo}
}

func (u *NotificationUsecase) Create(ctx context.Context, req domain.CreateNotificationRequest) (*domain.Notification, error) {
	if strings.TrimSpace(req.UserID) == "" {
		return nil, &domain.ValidationError{Message: "user_id is required"}
	}
	if strings.TrimSpace(req.Message) == "" {
		return nil, &domain.ValidationError{Message: "message is required"}
	}
	n := &domain.Notification{
		UserID:     req.UserID,
		Type:       orDefault(req.Type, domain.TypeSystem),
		Message:    req.Message,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
	}
	if err := u.repo.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

func (u *NotificationUsecase) List(ctx context.Context, userID string) ([]*domain.Notification, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListByUser(ctx, userID)
}

func (u *NotificationUsecase) MarkRead(ctx context.Context, userID, id string) error {
	return u.repo.MarkRead(ctx, userID, id)
}

// OnEvent превращает событие RabbitMQ-шины в уведомление:
//   - GamePurchased  → покупателю «Игра добавлена в библиотеку»
//   - ModerationDecided → разработчику «Игра одобрена/отклонена»
//   - UserBanned     → нарушителю «Аккаунт заблокирован»
//   - FriendRequest  → получателю «Новая заявка в друзья»
func (u *NotificationUsecase) OnEvent(ctx context.Context, ev domain.Event) error {
	n := &domain.Notification{}
	switch ev.Type {
	case "GamePurchased":
		n.UserID = ev.UserID
		n.Type = domain.TypePurchase
		n.Message = fmt.Sprintf("Игра «%s» добавлена в вашу библиотеку", ev.GameTitle)
		n.TargetType = "game"
		n.TargetID = ev.GameID
	case "GameModerated":
		n.UserID = ev.DeveloperID
		n.Type = domain.TypeModeration
		decision := "одобрена"
		if ev.Decision == "rejected" {
			decision = "отклонена"
		}
		n.Message = fmt.Sprintf("Ваша игра «%s» %s модерацией", ev.GameTitle, decision)
		n.TargetType = "game"
		n.TargetID = ev.GameID
	case "UserBanned":
		n.UserID = ev.TargetUserID
		n.Type = domain.TypeBan
		n.Message = "Ваш аккаунт заблокирован модератором: " + orDefault(ev.Reason, "нарушение правил")
	case "FriendRequest":
		n.UserID = ev.TargetUserID
		n.Type = domain.TypeFriendRequest
		n.Message = "Вам пришла новая заявка в друзья"
		n.TargetType = "user"
		n.TargetID = ev.UserID
	default:
		return nil
	}
	if n.UserID == "" {
		return nil
	}
	return u.repo.Create(ctx, n)
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

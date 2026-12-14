package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/steax/social-service/internal/domain"
)

type SocialUsecase struct {
	repo     domain.SocialRepository
	presence domain.PresenceStore
	events   domain.Events
}

func NewSocialUsecase(repo domain.SocialRepository, presence domain.PresenceStore, events domain.Events) *SocialUsecase {
	return &SocialUsecase{repo: repo, presence: presence, events: events}
}

// --- Друзья ---

func (u *SocialUsecase) CreateFriendRequest(ctx context.Context, fromUserID string, req domain.CreateFriendRequest) (*domain.FriendRequest, error) {
	toUserID := strings.TrimSpace(req.ToUserID)
	if strings.TrimSpace(fromUserID) == "" || toUserID == "" {
		return nil, &domain.ValidationError{Message: "to_user_id is required"}
	}
	if toUserID == fromUserID {
		return nil, &domain.ValidationError{Message: "cannot friend yourself"}
	}
	if ok, _ := u.repo.AreFriends(ctx, fromUserID, toUserID); ok {
		return nil, domain.ErrAlreadyFriends
	}

	fr := &domain.FriendRequest{
		FromUserID: fromUserID,
		ToUserID:   toUserID,
		Status:     domain.RequestPending,
	}
	if err := u.repo.CreateFriendRequest(ctx, fr); err != nil {
		return nil, err
	}

	// best-effort: уведомление получателю через шину.
	if u.events != nil {
		_ = u.events.FriendRequested(ctx, fromUserID, toUserID)
	}
	return fr, nil
}

func (u *SocialUsecase) ListIncoming(ctx context.Context, userID string) ([]*domain.FriendRequest, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListIncomingRequests(ctx, userID)
}

// RespondRequest принимает или отклоняет заявку (только получатель).
func (u *SocialUsecase) RespondRequest(ctx context.Context, userID, requestID, status string) (*domain.FriendRequest, error) {
	if status != domain.RequestAccepted && status != domain.RequestRejected {
		return nil, &domain.ValidationError{Message: "status must be accepted or rejected"}
	}
	fr, err := u.repo.GetFriendRequest(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if fr.ToUserID != userID {
		return nil, domain.ErrForbidden
	}
	if fr.Status != domain.RequestPending {
		return nil, domain.ErrInvalidInput
	}
	if err := u.repo.UpdateRequestStatus(ctx, requestID, status); err != nil {
		return nil, err
	}
	fr.Status = status

	if status == domain.RequestAccepted {
		if err := u.repo.AddFriend(ctx, fr.FromUserID, fr.ToUserID); err != nil {
			return nil, err
		}
	}
	return fr, nil
}

func (u *SocialUsecase) ListFriends(ctx context.Context, userID string) ([]*domain.Friend, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListFriends(ctx, userID)
}

func (u *SocialUsecase) RemoveFriend(ctx context.Context, userID, friendID string) error {
	if strings.TrimSpace(friendID) == "" {
		return &domain.ValidationError{Message: "missing friend id"}
	}
	return u.repo.RemoveFriend(ctx, userID, friendID)
}

// --- Онлайн-статус ---

func (u *SocialUsecase) Heartbeat(ctx context.Context, userID string) (*domain.Presence, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if err := u.presence.Heartbeat(ctx, userID); err != nil {
		return nil, err
	}
	return &domain.Presence{UserID: userID, Online: true}, nil
}

func (u *SocialUsecase) Presence(ctx context.Context, userID string) (*domain.Presence, error) {
	online, err := u.presence.IsOnline(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &domain.Presence{UserID: userID, Online: online}, nil
}

// --- Отзывы ---

func (u *SocialUsecase) CreateReview(ctx context.Context, userID, gameID string, req domain.CreateReviewRequest) (*domain.Review, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(gameID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id or game id"}
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, &domain.ValidationError{Message: "rating must be between 1 and 5"}
	}
	rev := &domain.Review{
		GameID: gameID,
		UserID: userID,
		Rating: req.Rating,
		Body:   strings.TrimSpace(req.Body),
	}
	if err := u.repo.CreateReview(ctx, rev); err != nil {
		return nil, err
	}
	return rev, nil
}

func (u *SocialUsecase) ListReviews(ctx context.Context, gameID string) ([]*domain.Review, error) {
	return u.repo.ListReviewsByGame(ctx, gameID)
}

// DeleteReview — автор отзыва или модератор.
func (u *SocialUsecase) DeleteReview(ctx context.Context, userID, role, reviewID string) error {
	rev, err := u.repo.GetReview(ctx, reviewID)
	if err != nil {
		return err
	}
	if rev.UserID != userID && role != "moderator" {
		return domain.ErrForbidden
	}
	return u.repo.DeleteReview(ctx, reviewID)
}

// --- Репорты ---

func (u *SocialUsecase) CreateReport(ctx context.Context, reporterID string, req domain.CreateReportRequest) (*domain.Report, error) {
	if strings.TrimSpace(reporterID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if req.TargetType != "review" && req.TargetType != "user" {
		return nil, &domain.ValidationError{Message: "target_type must be review or user"}
	}
	if strings.TrimSpace(req.TargetID) == "" || strings.TrimSpace(req.Reason) == "" {
		return nil, &domain.ValidationError{Message: "target_id and reason are required"}
	}
	rep := &domain.Report{
		ReporterID: reporterID,
		TargetType: req.TargetType,
		TargetID:   strings.TrimSpace(req.TargetID),
		Reason:     strings.TrimSpace(req.Reason),
		Status:     "open",
	}
	if err := u.repo.CreateReport(ctx, rep); err != nil {
		return nil, err
	}
	return rep, nil
}

func (u *SocialUsecase) ListOpenReports(ctx context.Context) ([]*domain.Report, error) {
	return u.repo.ListOpenReports(ctx)
}

// ResolveReport — вердикт модератора: dismiss | delete_review | ban_user.
// Бан публикуется в шину (user.banned → notification-service).
func (u *SocialUsecase) ResolveReport(ctx context.Context, reportID string, req domain.ResolveReportRequest) (*domain.Report, error) {
	rep, err := u.repo.GetReport(ctx, reportID)
	if err != nil {
		return nil, err
	}
	if rep.Status != "open" {
		return nil, domain.ErrReportResolved
	}

	switch req.Action {
	case domain.ActionDismiss:
		// жалоба отклонена, ничего не трогаем
	case domain.ActionDeleteReview:
		if rep.TargetType != "review" {
			return nil, &domain.ValidationError{Message: "delete_review applies only to review reports"}
		}
		if err := u.repo.DeleteReview(ctx, rep.TargetID); err != nil {
			return nil, err
		}
	case domain.ActionBanUser:
		if rep.TargetType != "user" {
			return nil, &domain.ValidationError{Message: "ban_user applies only to user reports"}
		}
		if u.events != nil {
			_ = u.events.UserBanned(ctx, rep.TargetID, rep.Reason)
		}
	default:
		return nil, &domain.ValidationError{Message: "action must be dismiss, delete_review or ban_user"}
	}

	if err := u.repo.ResolveReport(ctx, reportID, req.Action); err != nil {
		return nil, err
	}
	rep.Status = "resolved"
	rep.Resolution = req.Action
	now := time.Now().UTC()
	rep.ResolvedAt = &now
	return rep, nil
}

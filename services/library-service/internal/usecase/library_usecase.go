package usecase

import (
	"context"
	"strings"

	"github.com/steax/library-service/internal/domain"
)

type LibraryUsecase struct {
	repo domain.LibraryRepository
}

func NewLibraryUsecase(repo domain.LibraryRepository) *LibraryUsecase {
	return &LibraryUsecase{repo: repo}
}

func (u *LibraryUsecase) List(ctx context.Context, userID string) ([]*domain.Entry, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListByUser(ctx, userID)
}

func (u *LibraryUsecase) Get(ctx context.Context, userID, gameID string) (*domain.Entry, error) {
	return u.repo.GetEntry(ctx, userID, gameID)
}

func (u *LibraryUsecase) AddPlaytime(ctx context.Context, userID, gameID string, req domain.PlaytimeRequest) (*domain.Playtime, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if req.Seconds <= 0 {
		return nil, domain.ErrInvalidTime
	}
	total, err := u.repo.AddPlaytime(ctx, userID, gameID, req.Seconds)
	if err != nil {
		return nil, err
	}
	return &domain.Playtime{GameID: gameID, PlaytimeSeconds: total}, nil
}

func (u *LibraryUsecase) GetPlaytime(ctx context.Context, userID, gameID string) (*domain.Playtime, error) {
	entry, err := u.repo.GetEntry(ctx, userID, gameID)
	if err != nil {
		return nil, err
	}
	return &domain.Playtime{GameID: entry.GameID, PlaytimeSeconds: entry.PlaytimeSeconds}, nil
}

// OnGamePurchased — consumer game.purchased: выдаёт купленную игру.
func (u *LibraryUsecase) OnGamePurchased(ctx context.Context, ev domain.PurchaseEvent) error {
	if ev.UserID == "" || ev.GameID == "" {
		return nil
	}
	return u.repo.Grant(ctx, ev.UserID, ev.GameID, ev.GameTitle)
}

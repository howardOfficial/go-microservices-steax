package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/steax/store-catalog-service/internal/domain"
)

type GameUsecase struct {
	repo     domain.GameRepository
	cache    domain.GameCache
	events   domain.Events
}

func NewGameUsecase(repo domain.GameRepository, cache domain.GameCache, events domain.Events) *GameUsecase {
	return &GameUsecase{repo: repo, cache: cache, events: events}
}

// Create регистрирует новую игру разработчика в статусе draft.
func (u *GameUsecase) Create(ctx context.Context, developerID string, req domain.CreateGameRequest) (*domain.Game, error) {
	if strings.TrimSpace(developerID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	title := strings.TrimSpace(req.Title)
	if len(title) < 3 {
		return nil, &domain.ValidationError{Message: "title must be at least 3 characters"}
	}
	if req.PriceCents < 0 {
		return nil, &domain.ValidationError{Message: "price_cents must be >= 0"}
	}

	g := &domain.Game{
		DeveloperID: developerID,
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Genre:       strings.TrimSpace(req.Genre),
		PriceCents:  req.PriceCents,
		Status:      domain.StatusDraft,
	}
	if err := u.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

// Submit переводит игру из draft/rejected в pending — очередь модерации.
func (u *GameUsecase) Submit(ctx context.Context, developerID, gameID string) (*domain.Game, error) {
	g, err := u.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.DeveloperID != developerID {
		return nil, domain.ErrForbidden
	}
	if g.Status != domain.StatusDraft && g.Status != domain.StatusRejected {
		return nil, domain.ErrInvalidStatus
	}
	if err := u.repo.UpdateStatus(ctx, gameID, domain.StatusPending, ""); err != nil {
		return nil, err
	}
	g.Status = domain.StatusPending
	return g, nil
}

func (u *GameUsecase) Get(ctx context.Context, id string) (*domain.Game, error) {
	return u.repo.GetByID(ctx, id)
}

// ListPublished читает витрину через Redis-кэш.
func (u *GameUsecase) ListPublished(ctx context.Context) ([]*domain.Game, error) {
	if games, ok := u.cache.GetPublished(ctx); ok {
		return games, nil
	}
	games, err := u.repo.ListPublished(ctx)
	if err != nil {
		return nil, err
	}
	u.cache.SetPublished(ctx, games)
	return games, nil
}

func (u *GameUsecase) ListByDeveloper(ctx context.Context, developerID string) ([]*domain.Game, error) {
	if strings.TrimSpace(developerID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListByDeveloper(ctx, developerID)
}

func (u *GameUsecase) ListPending(ctx context.Context) ([]*domain.Game, error) {
	return u.repo.ListPending(ctx)
}

// Moderate — одобрение/отклонение релиза; после решения инвалидирует кэш
// витрины и публикует game.moderated для уведомления разработчика.
func (u *GameUsecase) Moderate(ctx context.Context, gameID string, req domain.ModerationRequest) (*domain.Game, error) {
	g, err := u.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.Status != domain.StatusPending {
		return nil, domain.ErrGameNotPending
	}

	var newStatus string
	switch req.Action {
	case domain.ActionApprove:
		newStatus = domain.StatusApproved
	case domain.ActionReject:
		newStatus = domain.StatusRejected
	default:
		return nil, &domain.ValidationError{Message: "action must be approve or reject"}
	}

	if err := u.repo.UpdateStatus(ctx, gameID, newStatus, strings.TrimSpace(req.Comment)); err != nil {
		return nil, err
	}
	g.Status = newStatus
	g.ModerationComment = strings.TrimSpace(req.Comment)

	u.cache.Invalidate(ctx)

	// best-effort: сбой публикации не должен ломать решение модератора.
	if u.events != nil {
		_ = u.events.GameModerated(ctx, domain.ModerationEvent{
			GameID:      g.ID,
			DeveloperID: g.DeveloperID,
			Title:       g.Title,
			Decision:    newStatus,
			TS:          time.Now().UTC(),
		})
	}
	return g, nil
}

// AddBuild загружает метаданные сборки игры разработчиком.
func (u *GameUsecase) AddBuild(ctx context.Context, developerID, gameID string, req domain.CreateBuildRequest) (*domain.Build, error) {
	g, err := u.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.DeveloperID != developerID {
		return nil, domain.ErrForbidden
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		return nil, &domain.ValidationError{Message: "version is required"}
	}
	b := &domain.Build{
		GameID:    gameID,
		Version:   version,
		Changelog: strings.TrimSpace(req.Changelog),
		URL:       strings.TrimSpace(req.URL),
	}
	if err := u.repo.CreateBuild(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (u *GameUsecase) ListBuilds(ctx context.Context, gameID string) ([]*domain.Build, error) {
	return u.repo.ListBuilds(ctx, gameID)
}

package usecase

import (
	"context"
	"strings"

	"github.com/steax/order-service/internal/domain"
)

// OrderUsecase реализует сценарий покупки:
// gRPC-цена в каталоге → gRPC-списание в кошельке → заказ → событие в RabbitMQ.
type OrderUsecase struct {
	repo    domain.OrderRepository
	catalog domain.CatalogClient
	wallet  domain.WalletClient
	events  domain.Events
}

func NewOrderUsecase(repo domain.OrderRepository, catalog domain.CatalogClient, wallet domain.WalletClient, events domain.Events) *OrderUsecase {
	return &OrderUsecase{repo: repo, catalog: catalog, wallet: wallet, events: events}
}

func (u *OrderUsecase) Create(ctx context.Context, userID string, req domain.CreateOrderRequest) (*domain.Order, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	gameID := strings.TrimSpace(req.GameID)
	if gameID == "" {
		return nil, &domain.ValidationError{Message: "game_id is required"}
	}

	// 1. Актуальная цена — gRPC store-catalog-service.
	quote, err := u.catalog.GetPrice(ctx, gameID)
	if err != nil {
		return nil, &domain.ValidationError{Message: "game not found or unavailable"}
	}

	// 2. Списание — gRPC billing-wallet-service.
	debit, err := u.wallet.Debit(ctx, userID, quote.PriceCents, "order:"+gameID)
	if err != nil {
		return nil, err
	}
	if !debit.OK {
		return nil, domain.ErrInsufficientFunds
	}

	// 3. Фиксируем заказ.
	order := &domain.Order{
		UserID:      userID,
		GameID:      quote.GameID,
		GameTitle:   quote.Title,
		DeveloperID: quote.DeveloperID,
		PriceCents:  quote.PriceCents,
		Status:      "paid",
	}
	if err := u.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	// 4. Событие game.purchased — best-effort: выдача игры, выплата и
	//    уведомление уходят в RabbitMQ и не должны ломать оплату.
	if u.events != nil {
		if err := u.events.GamePurchased(ctx, domain.PurchaseEvent{
			Type:        "GamePurchased",
			OrderID:     order.ID,
			UserID:      order.UserID,
			GameID:      order.GameID,
			GameTitle:   order.GameTitle,
			DeveloperID: order.DeveloperID,
			PriceCents:  order.PriceCents,
			TS:          order.CreatedAt,
		}); err != nil {
			// логируется на стороне publisher'а
			_ = err
		}
	}
	return order, nil
}

func (u *OrderUsecase) Get(ctx context.Context, userID, orderID string) (*domain.Order, error) {
	order, err := u.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, domain.ErrOrderNotFound
	}
	return order, nil
}

func (u *OrderUsecase) ListByUser(ctx context.Context, userID string) ([]*domain.Order, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListByUser(ctx, userID)
}

func (u *OrderUsecase) SalesStats(ctx context.Context, developerID string) ([]*domain.SalesStat, error) {
	if strings.TrimSpace(developerID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.SalesStats(ctx, developerID)
}

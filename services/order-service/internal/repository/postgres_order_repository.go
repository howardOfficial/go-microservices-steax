package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/steax/order-service/internal/domain"
)

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(ctx context.Context, o *domain.Order) error {
	if o.ID == "" {
		o.ID = uuid.NewString()
	}
	if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO orders (id, user_id, game_id, game_title, developer_id, price_cents, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(ctx, q, o.ID, o.UserID, o.GameID, o.GameTitle, o.DeveloperID, o.PriceCents, o.Status, o.CreatedAt)
	return err
}

const selectOrder = `SELECT id, user_id, game_id, game_title, developer_id, price_cents, status, created_at FROM orders`

func scanOrder(scan func(dest ...interface{}) error) (*domain.Order, error) {
	var o domain.Order
	if err := scan(&o.ID, &o.UserID, &o.GameID, &o.GameTitle, &o.DeveloperID, &o.PriceCents, &o.Status, &o.CreatedAt); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *PostgresOrderRepository) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	o, err := scanOrder(r.db.QueryRowContext(ctx, selectOrder+` WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	return o, err
}

func (r *PostgresOrderRepository) ListByUser(ctx context.Context, userID string) ([]*domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, selectOrder+` WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Order
	for rows.Next() {
		o, err := scanOrder(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// SalesStats агрегирует продажи игр разработчика (статистика витрины).
func (r *PostgresOrderRepository) SalesStats(ctx context.Context, developerID string) ([]*domain.SalesStat, error) {
	const q = `SELECT game_id, game_title, COUNT(*) AS copies, COALESCE(SUM(price_cents), 0) AS revenue
		FROM orders WHERE developer_id = $1
		GROUP BY game_id, game_title ORDER BY revenue DESC`
	rows, err := r.db.QueryContext(ctx, q, developerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.SalesStat
	for rows.Next() {
		var s domain.SalesStat
		if err := rows.Scan(&s.GameID, &s.GameTitle, &s.CopiesSold, &s.RevenueCents); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

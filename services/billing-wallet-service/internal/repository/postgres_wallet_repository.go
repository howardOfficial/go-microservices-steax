package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/steax/billing-wallet-service/internal/domain"
)

type PostgresWalletRepository struct {
	db *sql.DB
}

func NewPostgresWalletRepository(db *sql.DB) *PostgresWalletRepository {
	return &PostgresWalletRepository{db: db}
}

// EnsureExists создаёт кошелёк с нулевым балансом, если его ещё нет.
func (r *PostgresWalletRepository) EnsureExists(ctx context.Context, userID string) error {
	const q = `INSERT INTO wallets (user_id, balance_cents, updated_at) VALUES ($1, 0, $2)
		ON CONFLICT (user_id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, q, userID, time.Now().UTC())
	return err
}

func (r *PostgresWalletRepository) GetBalance(ctx context.Context, userID string) (int64, error) {
	if err := r.EnsureExists(ctx, userID); err != nil {
		return 0, err
	}
	var balance int64
	const q = `SELECT balance_cents FROM wallets WHERE user_id = $1`
	err := r.db.QueryRowContext(ctx, q, userID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrWalletNotFound
	}
	return balance, err
}

// Apply атомарно применяет операцию: положительный delta — зачисление,
// отрицательный — списание. Списание доступно только при достаточном балансе
// (CHECK + условие в WHERE защищают от гонок без явных блокировок).
func (r *PostgresWalletRepository) Apply(ctx context.Context, userID string, kind string, deltaCents int64, ref string) (int64, error) {
	if deltaCents == 0 {
		return 0, domain.ErrInvalidAmount
	}
	if err := r.EnsureExists(ctx, userID); err != nil {
		return 0, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	const upd = `UPDATE wallets SET balance_cents = balance_cents + $1, updated_at = $2
		WHERE user_id = $3 AND balance_cents + $1 >= 0
		RETURNING balance_cents`
	var balance int64
	err = tx.QueryRowContext(ctx, upd, deltaCents, time.Now().UTC(), userID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrInsufficientFunds
	}
	if err != nil {
		return 0, err
	}

	const txn = `INSERT INTO transactions (id, user_id, kind, amount_cents, ref, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	if _, err := tx.ExecContext(ctx, txn, uuid.NewString(), userID, kind, deltaCents, ref, time.Now().UTC()); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance, nil
}

func (r *PostgresWalletRepository) ListTransactions(ctx context.Context, userID string) ([]*domain.Transaction, error) {
	const q = `SELECT id, user_id, kind, amount_cents, ref, created_at
		FROM transactions WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.Kind, &t.AmountCents, &t.Ref, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

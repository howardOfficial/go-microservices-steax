package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/steax/library-service/internal/domain"
)

type PostgresLibraryRepository struct {
	db *sql.DB
}

func NewPostgresLibraryRepository(db *sql.DB) *PostgresLibraryRepository {
	return &PostgresLibraryRepository{db: db}
}

// Grant выдаёт игру: повторная покупка не дублирует запись.
func (r *PostgresLibraryRepository) Grant(ctx context.Context, userID, gameID, gameTitle string) error {
	const q = `INSERT INTO library_entries (user_id, game_id, game_title, granted_at, playtime_seconds)
		VALUES ($1, $2, $3, $4, 0)
		ON CONFLICT (user_id, game_id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, q, userID, gameID, gameTitle, time.Now().UTC())
	return err
}

const selectEntry = `SELECT user_id, game_id, game_title, granted_at, playtime_seconds FROM library_entries`

func scanEntry(scan func(dest ...interface{}) error) (*domain.Entry, error) {
	var e domain.Entry
	if err := scan(&e.UserID, &e.GameID, &e.GameTitle, &e.GrantedAt, &e.PlaytimeSeconds); err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *PostgresLibraryRepository) ListByUser(ctx context.Context, userID string) ([]*domain.Entry, error) {
	q := selectEntry + ` WHERE user_id = $1 ORDER BY granted_at DESC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Entry
	for rows.Next() {
		e, err := scanEntry(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PostgresLibraryRepository) GetEntry(ctx context.Context, userID, gameID string) (*domain.Entry, error) {
	q := selectEntry + ` WHERE user_id = $1 AND game_id = $2`
	e, err := scanEntry(r.db.QueryRowContext(ctx, q, userID, gameID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrGameNotOwned
	}
	return e, err
}

// AddPlaytime накапливает секунды игры и возвращает новый итог.
func (r *PostgresLibraryRepository) AddPlaytime(ctx context.Context, userID, gameID string, seconds int64) (int64, error) {
	const q = `UPDATE library_entries SET playtime_seconds = playtime_seconds + $1
		WHERE user_id = $2 AND game_id = $3
		RETURNING playtime_seconds`
	var total int64
	err := r.db.QueryRowContext(ctx, q, seconds, userID, gameID).Scan(&total)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrGameNotOwned
	}
	return total, err
}

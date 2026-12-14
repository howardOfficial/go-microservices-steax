package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/steax/store-catalog-service/internal/domain"
)

type PostgresGameRepository struct {
	db *sql.DB
}

func NewPostgresGameRepository(db *sql.DB) *PostgresGameRepository {
	return &PostgresGameRepository{db: db}
}

func (r *PostgresGameRepository) Create(ctx context.Context, g *domain.Game) error {
	if g.ID == "" {
		g.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now
	}
	g.UpdatedAt = now

	const q = `INSERT INTO games (id, developer_id, title, description, genre, price_cents, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.ExecContext(ctx, q, g.ID, g.DeveloperID, g.Title, g.Description, g.Genre, g.PriceCents, g.Status, g.CreatedAt, g.UpdatedAt)
	return err
}

const selectGame = `SELECT id, developer_id, title, description, genre, price_cents, status, moderation_comment, created_at, updated_at FROM games`

func scanGame(scan func(dest ...interface{}) error) (*domain.Game, error) {
	var g domain.Game
	if err := scan(&g.ID, &g.DeveloperID, &g.Title, &g.Description, &g.Genre, &g.PriceCents, &g.Status, &g.ModerationComment, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *PostgresGameRepository) GetByID(ctx context.Context, id string) (*domain.Game, error) {
	g, err := scanGame(r.db.QueryRowContext(ctx, selectGame+` WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrGameNotFound
	}
	return g, err
}

func (r *PostgresGameRepository) ListPublished(ctx context.Context) ([]*domain.Game, error) {
	q := selectGame + ` WHERE status = 'approved' ORDER BY created_at DESC`
	return r.queryGames(ctx, q)
}

func (r *PostgresGameRepository) ListByDeveloper(ctx context.Context, developerID string) ([]*domain.Game, error) {
	q := selectGame + ` WHERE developer_id = $1 ORDER BY created_at DESC`
	return r.queryGames(ctx, q, developerID)
}

func (r *PostgresGameRepository) ListPending(ctx context.Context) ([]*domain.Game, error) {
	q := selectGame + ` WHERE status = 'pending' ORDER BY created_at ASC`
	return r.queryGames(ctx, q)
}

func (r *PostgresGameRepository) queryGames(ctx context.Context, q string, args ...interface{}) ([]*domain.Game, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Game
	for rows.Next() {
		g, err := scanGame(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *PostgresGameRepository) UpdateStatus(ctx context.Context, id, status, comment string) error {
	const q = `UPDATE games SET status = $1, moderation_comment = $2, updated_at = $3 WHERE id = $4`
	res, err := r.db.ExecContext(ctx, q, status, comment, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrGameNotFound
	}
	return nil
}

func (r *PostgresGameRepository) CreateBuild(ctx context.Context, b *domain.Build) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO builds (id, game_id, version, changelog, url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, q, b.ID, b.GameID, b.Version, b.Changelog, b.URL, b.CreatedAt)
	return err
}

const selectBuild = `SELECT id, game_id, version, changelog, url, created_at FROM builds`

func scanBuild(scan func(dest ...interface{}) error) (*domain.Build, error) {
	var b domain.Build
	if err := scan(&b.ID, &b.GameID, &b.Version, &b.Changelog, &b.URL, &b.CreatedAt); err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *PostgresGameRepository) ListBuilds(ctx context.Context, gameID string) ([]*domain.Build, error) {
	rows, err := r.db.QueryContext(ctx, selectBuild+` WHERE game_id = $1 ORDER BY created_at DESC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Build
	for rows.Next() {
		b, err := scanBuild(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

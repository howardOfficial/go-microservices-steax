package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/steax/social-service/internal/domain"
)

type PostgresSocialRepository struct {
	db *sql.DB
}

func NewPostgresSocialRepository(db *sql.DB) *PostgresSocialRepository {
	return &PostgresSocialRepository{db: db}
}

// --- Friend requests ---

func (r *PostgresSocialRepository) CreateFriendRequest(ctx context.Context, req *domain.FriendRequest) error {
	if req.ID == "" {
		req.ID = uuid.NewString()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO friend_requests (id, from_user_id, to_user_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, q, req.ID, req.FromUserID, req.ToUserID, req.Status, req.CreatedAt)
	if err != nil {
		var pgErr interface{ ErrorCode() string }
		if errors.As(err, &pgErr) && pgErr.ErrorCode() == "23505" {
			return domain.ErrRequestExists
		}
		return err
	}
	return nil
}

const selectRequest = `SELECT id, from_user_id, to_user_id, status, created_at FROM friend_requests`

func scanRequest(scan func(dest ...interface{}) error) (*domain.FriendRequest, error) {
	var fr domain.FriendRequest
	if err := scan(&fr.ID, &fr.FromUserID, &fr.ToUserID, &fr.Status, &fr.CreatedAt); err != nil {
		return nil, err
	}
	return &fr, nil
}

func (r *PostgresSocialRepository) GetFriendRequest(ctx context.Context, id string) (*domain.FriendRequest, error) {
	fr, err := scanRequest(r.db.QueryRowContext(ctx, selectRequest+` WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return fr, err
}

func (r *PostgresSocialRepository) ListIncomingRequests(ctx context.Context, userID string) ([]*domain.FriendRequest, error) {
	q := selectRequest + ` WHERE to_user_id = $1 AND status = 'pending' ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.FriendRequest
	for rows.Next() {
		fr, err := scanRequest(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, fr)
	}
	return out, rows.Err()
}

func (r *PostgresSocialRepository) UpdateRequestStatus(ctx context.Context, id, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE friend_requests SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// --- Friends ---

func (r *PostgresSocialRepository) AddFriend(ctx context.Context, userID, friendID string) error {
	now := time.Now().UTC()
	const q = `INSERT INTO friends (user_id, friend_id, created_at) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, friend_id) DO NOTHING`
	if _, err := r.db.ExecContext(ctx, q, userID, friendID, now); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, q, friendID, userID, now)
	return err
}

func (r *PostgresSocialRepository) ListFriends(ctx context.Context, userID string) ([]*domain.Friend, error) {
	const q = `SELECT user_id, friend_id, created_at FROM friends WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Friend
	for rows.Next() {
		var f domain.Friend
		if err := rows.Scan(&f.UserID, &f.FriendID, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &f)
	}
	return out, rows.Err()
}

func (r *PostgresSocialRepository) AreFriends(ctx context.Context, userID, friendID string) (bool, error) {
	const q = `SELECT 1 FROM friends WHERE user_id = $1 AND friend_id = $2`
	var one int
	err := r.db.QueryRowContext(ctx, q, userID, friendID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *PostgresSocialRepository) RemoveFriend(ctx context.Context, userID, friendID string) error {
	const q = `DELETE FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`
	_, err := r.db.ExecContext(ctx, q, userID, friendID)
	return err
}

// --- Reviews ---

func (r *PostgresSocialRepository) CreateReview(ctx context.Context, rev *domain.Review) error {
	if rev.ID == "" {
		rev.ID = uuid.NewString()
	}
	if rev.CreatedAt.IsZero() {
		rev.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO reviews (id, game_id, user_id, rating, body, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, q, rev.ID, rev.GameID, rev.UserID, rev.Rating, rev.Body, rev.CreatedAt)
	if err != nil {
		var pgErr interface{ ErrorCode() string }
		if errors.As(err, &pgErr) && pgErr.ErrorCode() == "23505" {
			return domain.ErrReviewExists
		}
		return err
	}
	return nil
}

const selectReview = `SELECT id, game_id, user_id, rating, body, created_at FROM reviews`

func scanReview(scan func(dest ...interface{}) error) (*domain.Review, error) {
	var rev domain.Review
	if err := scan(&rev.ID, &rev.GameID, &rev.UserID, &rev.Rating, &rev.Body, &rev.CreatedAt); err != nil {
		return nil, err
	}
	return &rev, nil
}

func (r *PostgresSocialRepository) GetReview(ctx context.Context, id string) (*domain.Review, error) {
	rev, err := scanReview(r.db.QueryRowContext(ctx, selectReview+` WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return rev, err
}

func (r *PostgresSocialRepository) ListReviewsByGame(ctx context.Context, gameID string) ([]*domain.Review, error) {
	q := selectReview + ` WHERE game_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Review
	for rows.Next() {
		rev, err := scanReview(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rev)
	}
	return out, rows.Err()
}

func (r *PostgresSocialRepository) DeleteReview(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// --- Reports ---

func (r *PostgresSocialRepository) CreateReport(ctx context.Context, rep *domain.Report) error {
	if rep.ID == "" {
		rep.ID = uuid.NewString()
	}
	if rep.CreatedAt.IsZero() {
		rep.CreatedAt = time.Now().UTC()
	}
	const q = `INSERT INTO reports (id, reporter_id, target_type, target_id, reason, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, q, rep.ID, rep.ReporterID, rep.TargetType, rep.TargetID, rep.Reason, rep.Status, rep.CreatedAt)
	return err
}

const selectReport = `SELECT id, reporter_id, target_type, target_id, reason, status, resolution, created_at, resolved_at FROM reports`

func scanReport(scan func(dest ...interface{}) error) (*domain.Report, error) {
	var rep domain.Report
	if err := scan(&rep.ID, &rep.ReporterID, &rep.TargetType, &rep.TargetID, &rep.Reason, &rep.Status, &rep.Resolution, &rep.CreatedAt, &rep.ResolvedAt); err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *PostgresSocialRepository) GetReport(ctx context.Context, id string) (*domain.Report, error) {
	rep, err := scanReport(r.db.QueryRowContext(ctx, selectReport+` WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return rep, err
}

func (r *PostgresSocialRepository) ListOpenReports(ctx context.Context) ([]*domain.Report, error) {
	q := selectReport + ` WHERE status = 'open' ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Report
	for rows.Next() {
		rep, err := scanReport(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rep)
	}
	return out, rows.Err()
}

func (r *PostgresSocialRepository) ResolveReport(ctx context.Context, id, resolution string) error {
	now := time.Now().UTC()
	const q = `UPDATE reports SET status = 'resolved', resolution = $1, resolved_at = $2
		WHERE id = $3 AND status = 'open'`
	res, err := r.db.ExecContext(ctx, q, resolution, now, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrReportResolved
	}
	return nil
}

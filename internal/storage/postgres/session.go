package postgres

import (
	"context"
	"errors"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepo struct {
	pool *pgxpool.Pool
}

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) Create(session models.Session) error {
	userID, err := parseID(session.UserID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(context.Background(), `
INSERT INTO sessions (token, user_id, expires_at, created_at) VALUES ($1, $2, $3, $4)
ON CONFLICT (token) DO UPDATE SET user_id = EXCLUDED.user_id, expires_at = EXCLUDED.expires_at`,
		session.Token, userID, session.ExpiresAt, session.CreatedAt)
	return err
}

func (r *SessionRepo) GetByToken(token string) (models.Session, error) {
	var session models.Session
	var userID int
	err := r.pool.QueryRow(context.Background(), `SELECT token, user_id, expires_at, created_at FROM sessions WHERE token = $1`, token).Scan(&session.Token, &userID, &session.ExpiresAt, &session.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Session{}, storage.ErrNotFound
	}
	if err != nil {
		return models.Session{}, err
	}
	session.UserID = itoa(userID)
	if session.Expired() {
		_ = r.Delete(token)
		return models.Session{}, storage.ErrNotFound
	}
	return session, nil
}

func (r *SessionRepo) Delete(token string) error {
	_, err := r.pool.Exec(context.Background(), `DELETE FROM sessions WHERE token = $1`, token)
	return err
}

func itoa(value int) string {
	return strconvItoa(value)
}

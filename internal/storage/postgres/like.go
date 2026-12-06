package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LikeRepo struct {
	pool *pgxpool.Pool
}

func NewLikeRepo(pool *pgxpool.Pool) *LikeRepo {
	return &LikeRepo{pool: pool}
}

func (r *LikeRepo) Create(like models.Like) (models.Like, error) {
	userID, err := parseID(like.UserID)
	if err != nil {
		return models.Like{}, err
	}
	trackID, err := parseID(like.TrackID)
	if err != nil {
		return models.Like{}, err
	}
	_, err = r.pool.Exec(context.Background(), `
INSERT INTO users_likes (user_id, composition_id) VALUES ($1, $2)`, userID, trackID)
	if err != nil {
		if isUnique(err) {
			return models.Like{}, errors.New("already liked")
		}
		if isForeignKey(err) {
			return models.Like{}, storage.ErrNotFound
		}
		return models.Like{}, err
	}
	like.ID = likeKey(like.UserID, like.TrackID)
	like.CreatedAt = time.Now().UTC()
	return like, nil
}

func (r *LikeRepo) GetByID(id string) (models.Like, error) {
	userID, trackID, err := splitLikeKey(id)
	if err != nil {
		return models.Like{}, err
	}
	liked, err := r.IsLiked(userID, trackID)
	if err != nil || !liked {
		if err == nil {
			err = storage.ErrNotFound
		}
		return models.Like{}, err
	}
	return models.Like{ID: likeKey(userID, trackID), UserID: userID, TrackID: trackID}, nil
}

func (r *LikeRepo) GetByUserID(userID string) ([]models.Like, error) {
	parsed, err := parseID(userID)
	if err != nil {
		return []models.Like{}, nil
	}
	return r.list(`SELECT user_id, composition_id FROM users_likes WHERE user_id = $1 ORDER BY composition_id`, parsed)
}

func (r *LikeRepo) GetByTrackID(trackID string) ([]models.Like, error) {
	parsed, err := parseID(trackID)
	if err != nil {
		return []models.Like{}, nil
	}
	return r.list(`SELECT user_id, composition_id FROM users_likes WHERE composition_id = $1 ORDER BY user_id`, parsed)
}

func (r *LikeRepo) IsLiked(userID, trackID string) (bool, error) {
	uid, err := parseID(userID)
	if err != nil {
		return false, nil
	}
	tid, err := parseID(trackID)
	if err != nil {
		return false, nil
	}
	var exists bool
	err = r.pool.QueryRow(context.Background(), `
SELECT EXISTS(SELECT 1 FROM users_likes WHERE user_id = $1 AND composition_id = $2)`, uid, tid).Scan(&exists)
	return exists, err
}

func (r *LikeRepo) Delete(id string) error {
	userID, trackID, err := splitLikeKey(id)
	if err != nil {
		return err
	}
	return r.DeleteByUserAndTrack(userID, trackID)
}

func (r *LikeRepo) DeleteByUserAndTrack(userID, trackID string) error {
	uid, err := parseID(userID)
	if err != nil {
		return err
	}
	tid, err := parseID(trackID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `
DELETE FROM users_likes WHERE user_id = $1 AND composition_id = $2`, uid, tid)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *LikeRepo) list(query string, arg any) ([]models.Like, error) {
	rows, err := r.pool.Query(context.Background(), query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	likes := []models.Like{}
	for rows.Next() {
		var userID, trackID int
		if err := rows.Scan(&userID, &trackID); err != nil {
			return nil, err
		}
		user := strconvItoa(userID)
		track := strconvItoa(trackID)
		likes = append(likes, models.Like{ID: likeKey(user, track), UserID: user, TrackID: track})
	}
	return likes, rows.Err()
}

func likeKey(userID, trackID string) string {
	return userID + ":" + trackID
}

func splitLikeKey(value string) (string, string, error) {
	userID, trackID, ok := strings.Cut(value, ":")
	if !ok || userID == "" || trackID == "" {
		return "", "", storage.ErrNotFound
	}
	return userID, trackID, nil
}

func strconvItoa(value int) string {
	return fmt.Sprintf("%d", value)
}

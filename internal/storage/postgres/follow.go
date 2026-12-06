package postgres

import (
	"context"
	"strconv"
	"time"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FollowRepo struct {
	pool *pgxpool.Pool
}

func NewFollowRepo(pool *pgxpool.Pool) *FollowRepo {
	return &FollowRepo{pool: pool}
}

func (r *FollowRepo) Create(follow models.Follow) (models.Follow, error) {
	userID, err := parseID(follow.UserID)
	if err != nil {
		return models.Follow{}, err
	}
	artistID, err := parseID(follow.ArtistID)
	if err != nil {
		return models.Follow{}, err
	}
	var id int
	var created time.Time
	err = r.pool.QueryRow(context.Background(), `
INSERT INTO follows (user_id, artist_user_id) VALUES ($1, $2)
RETURNING id, created_at`, userID, artistID).Scan(&id, &created)
	if err != nil {
		if isUnique(err) {
			return models.Follow{}, storage.ErrEmailTaken
		}
		if isForeignKey(err) {
			return models.Follow{}, storage.ErrNotFound
		}
		return models.Follow{}, err
	}
	follow.ID = strconv.Itoa(id)
	follow.CreatedAt = created
	return follow, nil
}

func (r *FollowRepo) GetByID(id string) (models.Follow, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Follow{}, err
	}
	return r.one(`WHERE id = $1`, parsed)
}

func (r *FollowRepo) GetByUserID(userID string) ([]models.Follow, error) {
	parsed, err := parseID(userID)
	if err != nil {
		return []models.Follow{}, nil
	}
	return r.many(`WHERE user_id = $1 ORDER BY id`, parsed)
}

func (r *FollowRepo) GetByArtistID(artistID string) ([]models.Follow, error) {
	parsed, err := parseID(artistID)
	if err != nil {
		return []models.Follow{}, nil
	}
	return r.many(`WHERE artist_user_id = $1 ORDER BY id`, parsed)
}

func (r *FollowRepo) IsFollowing(userID, artistID string) (bool, error) {
	user, err := parseID(userID)
	if err != nil {
		return false, nil
	}
	artist, err := parseID(artistID)
	if err != nil {
		return false, nil
	}
	var exists bool
	err = r.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM follows WHERE user_id = $1 AND artist_user_id = $2)`, user, artist).Scan(&exists)
	return exists, err
}

func (r *FollowRepo) Delete(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM follows WHERE id = $1`, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *FollowRepo) DeleteByUserAndArtist(userID, artistID string) error {
	user, err := parseID(userID)
	if err != nil {
		return err
	}
	artist, err := parseID(artistID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM follows WHERE user_id = $1 AND artist_user_id = $2`, user, artist)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *FollowRepo) one(where string, arg any) (models.Follow, error) {
	rows, err := r.many(where, arg)
	if err != nil {
		return models.Follow{}, err
	}
	if len(rows) == 0 {
		return models.Follow{}, storage.ErrNotFound
	}
	return rows[0], nil
}

func (r *FollowRepo) many(where string, arg any) ([]models.Follow, error) {
	rows, err := r.pool.Query(context.Background(), `SELECT id, user_id, artist_user_id, created_at FROM follows `+where, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	follows := []models.Follow{}
	for rows.Next() {
		var follow models.Follow
		var id, userID, artistID int
		if err := rows.Scan(&id, &userID, &artistID, &follow.CreatedAt); err != nil {
			return nil, err
		}
		follow.ID = strconv.Itoa(id)
		follow.UserID = strconv.Itoa(userID)
		follow.ArtistID = strconv.Itoa(artistID)
		follows = append(follows, follow)
	}
	return follows, rows.Err()
}

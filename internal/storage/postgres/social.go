package postgres

import (
	"context"
	"strconv"
	"time"

	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Comment struct {
	ID        string
	UserID    string
	Username  string
	TrackID   string
	Text      string
	CreatedAt time.Time
}

type HistoryItem struct {
	TrackID  string
	PlayedAt time.Time
}

type SocialRepo struct {
	pool *pgxpool.Pool
}

func NewSocialRepo(pool *pgxpool.Pool) *SocialRepo {
	return &SocialRepo{pool: pool}
}

func (r *SocialRepo) ListComments(trackID string) ([]Comment, error) {
	id, err := parseID(trackID)
	if err != nil {
		return []Comment{}, nil
	}
	rows, err := r.pool.Query(context.Background(), `
SELECT c.id, c.user_id, u.login, c.composition_id, c.body, c.created_at
FROM comments c JOIN users u ON u.id = c.user_id
WHERE c.composition_id = $1 ORDER BY c.created_at DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := []Comment{}
	for rows.Next() {
		var comment Comment
		var commentID, userID, compositionID int
		if err := rows.Scan(&commentID, &userID, &comment.Username, &compositionID, &comment.Text, &comment.CreatedAt); err != nil {
			return nil, err
		}
		comment.ID = strconv.Itoa(commentID)
		comment.UserID = strconv.Itoa(userID)
		comment.TrackID = strconv.Itoa(compositionID)
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func (r *SocialRepo) AddComment(userID, trackID, text string) (Comment, error) {
	user, err := parseID(userID)
	if err != nil {
		return Comment{}, err
	}
	track, err := parseID(trackID)
	if err != nil {
		return Comment{}, err
	}
	var id int
	var created time.Time
	err = r.pool.QueryRow(context.Background(), `
INSERT INTO comments (user_id, composition_id, body) VALUES ($1, $2, $3) RETURNING id, created_at`, user, track, text).Scan(&id, &created)
	if err != nil {
		return Comment{}, err
	}
	rows, err := r.ListComments(trackID)
	if err != nil {
		return Comment{}, err
	}
	for _, comment := range rows {
		if comment.ID == strconv.Itoa(id) {
			return comment, nil
		}
	}
	return Comment{ID: strconv.Itoa(id), UserID: userID, TrackID: trackID, Text: text, CreatedAt: created}, nil
}

func (r *SocialRepo) DeleteComment(id, userID string) error {
	commentID, err := parseID(id)
	if err != nil {
		return err
	}
	user, err := parseID(userID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM comments WHERE id = $1 AND user_id = $2`, commentID, user)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *SocialRepo) AddHistory(userID, trackID string) error {
	user, err := parseID(userID)
	if err != nil {
		return err
	}
	track, err := parseID(trackID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(context.Background(), `INSERT INTO listening_history (user_id, composition_id) VALUES ($1, $2)`, user, track)
	if isForeignKey(err) {
		return storage.ErrNotFound
	}
	return err
}

func (r *SocialRepo) ListHistory(userID string, limit int) ([]HistoryItem, error) {
	user, err := parseID(userID)
	if err != nil {
		return []HistoryItem{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := r.pool.Query(context.Background(), `
SELECT composition_id::text, played_at FROM listening_history
WHERE user_id = $1 ORDER BY played_at DESC LIMIT $2`, user, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HistoryItem{}
	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.TrackID, &item.PlayedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

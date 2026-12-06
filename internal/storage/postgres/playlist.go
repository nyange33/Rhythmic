package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlaylistRepo struct {
	pool *pgxpool.Pool
}

func NewPlaylistRepo(pool *pgxpool.Pool) *PlaylistRepo {
	return &PlaylistRepo{pool: pool}
}

func (r *PlaylistRepo) Create(playlist models.Playlist) (models.Playlist, error) {
	userID, err := parseID(playlist.UserID)
	if err != nil {
		return models.Playlist{}, err
	}
	ctx := context.Background()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.Playlist{}, err
	}
	defer tx.Rollback(ctx)

	var id int
	if err := tx.QueryRow(ctx, `INSERT INTO playlists (name, user_id, description, cover_url, is_public) VALUES ($1, $2, $3, $4, $5) RETURNING id`, strings.TrimSpace(playlist.Name), userID, playlist.Description, playlist.CoverURL, playlist.IsPublic).Scan(&id); err != nil {
		if isForeignKey(err) {
			return models.Playlist{}, storage.ErrNotFound
		}
		return models.Playlist{}, err
	}
	for _, trackID := range playlist.TrackIDs {
		parsed, err := parseID(trackID)
		if err != nil {
			continue
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO compositions_playlists (composition_id, playlist_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING`, parsed, id); err != nil && !isForeignKey(err) {
			return models.Playlist{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Playlist{}, err
	}
	return r.GetByID(strconv.Itoa(id))
}

func (r *PlaylistRepo) GetByID(id string) (models.Playlist, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Playlist{}, err
	}
	var playlist models.Playlist
	var userID int
	var createdAt time.Time
	err = r.pool.QueryRow(context.Background(), `SELECT id, name, user_id, COALESCE(description, ''), COALESCE(cover_url, ''), is_public, created_at FROM playlists WHERE id = $1`, parsed).Scan(&parsed, &playlist.Name, &userID, &playlist.Description, &playlist.CoverURL, &playlist.IsPublic, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Playlist{}, storage.ErrNotFound
		}
		return models.Playlist{}, err
	}
	playlist.ID = strconv.Itoa(parsed)
	playlist.UserID = strconv.Itoa(userID)
	playlist.CreatedAt = createdAt
	playlist.UpdatedAt = createdAt
	playlist.TrackIDs, err = r.trackIDs(parsed)
	if err != nil {
		return models.Playlist{}, err
	}
	return playlist, nil
}

func (r *PlaylistRepo) GetByUserID(userID string) ([]models.Playlist, error) {
	parsed, err := parseID(userID)
	if err != nil {
		return []models.Playlist{}, nil
	}
	rows, err := r.pool.Query(context.Background(), `SELECT id FROM playlists WHERE user_id = $1 ORDER BY id`, parsed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, strconv.Itoa(id))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	playlists := make([]models.Playlist, 0, len(ids))
	for _, id := range ids {
		playlist, err := r.GetByID(id)
		if err != nil {
			return nil, err
		}
		playlists = append(playlists, playlist)
	}
	return playlists, nil
}

func (r *PlaylistRepo) Update(id string, playlist models.Playlist) (models.Playlist, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Playlist{}, err
	}
	name := strings.TrimSpace(playlist.Name)
	if name == "" {
		return r.GetByID(id)
	}
	tag, err := r.pool.Exec(context.Background(), `UPDATE playlists SET name = $1, description = $2, cover_url = $3, is_public = $4 WHERE id = $5`, name, playlist.Description, playlist.CoverURL, playlist.IsPublic, parsed)
	if err != nil {
		return models.Playlist{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Playlist{}, storage.ErrNotFound
	}
	return r.GetByID(id)
}

func (r *PlaylistRepo) Delete(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM playlists WHERE id = $1`, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *PlaylistRepo) AddTrack(playlistID, trackID string) error {
	playlist, err := parseID(playlistID)
	if err != nil {
		return err
	}
	track, err := parseID(trackID)
	if err != nil {
		return err
	}
	var exists bool
	if err := r.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM playlists WHERE id = $1)`, playlist).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return storage.ErrNotFound
	}
	_, err = r.pool.Exec(context.Background(), `
INSERT INTO compositions_playlists (composition_id, playlist_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING`, track, playlist)
	if isForeignKey(err) {
		return storage.ErrNotFound
	}
	return err
}

func (r *PlaylistRepo) RemoveTrack(playlistID, trackID string) error {
	playlist, err := parseID(playlistID)
	if err != nil {
		return err
	}
	track, err := parseID(trackID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `
DELETE FROM compositions_playlists WHERE playlist_id = $1 AND composition_id = $2`, playlist, track)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *PlaylistRepo) trackIDs(playlistID int) ([]string, error) {
	rows, err := r.pool.Query(context.Background(), `
SELECT composition_id FROM compositions_playlists WHERE playlist_id = $1 ORDER BY composition_id`, playlistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, strconv.Itoa(id))
	}
	return ids, rows.Err()
}

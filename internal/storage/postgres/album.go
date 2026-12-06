package postgres

import (
	"context"
	"strconv"
	"strings"
	"time"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AlbumRepo struct {
	pool *pgxpool.Pool
}

func NewAlbumRepo(pool *pgxpool.Pool) *AlbumRepo {
	return &AlbumRepo{pool: pool}
}

func (r *AlbumRepo) Create(album models.Album) (models.Album, error) {
	userID, err := parseID(album.ArtistID)
	if err != nil {
		return models.Album{}, storage.ErrArtistRequired
	}
	ctx := context.Background()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.Album{}, err
	}
	defer tx.Rollback(ctx)
	var id int
	err = tx.QueryRow(ctx, `
INSERT INTO albums (title, user_id, cover_url, release_date, genre)
VALUES ($1, $2, $3, $4, $5) RETURNING id`, strings.TrimSpace(album.Title), userID, album.CoverURL, album.ReleaseDate, album.Genre).Scan(&id)
	if err != nil {
		if isForeignKey(err) {
			return models.Album{}, storage.ErrNotFound
		}
		return models.Album{}, err
	}
	for _, trackID := range album.TrackIDs {
		parsed, err := parseID(trackID)
		if err != nil {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO album_tracks (album_id, composition_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, parsed); err != nil && !isForeignKey(err) {
			return models.Album{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Album{}, err
	}
	return r.GetByID(strconv.Itoa(id))
}

func (r *AlbumRepo) GetByID(id string) (models.Album, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Album{}, err
	}
	album, err := r.one(`WHERE a.id = $1`, parsed)
	if err != nil {
		return models.Album{}, err
	}
	return album, nil
}

func (r *AlbumRepo) GetByArtistID(artistID string) ([]models.Album, error) {
	parsed, err := parseID(artistID)
	if err != nil {
		return []models.Album{}, nil
	}
	return r.many(`WHERE a.user_id = $1 ORDER BY a.id`, parsed)
}

func (r *AlbumRepo) GetAll() ([]models.Album, error) {
	return r.many(`ORDER BY a.id`)
}

func (r *AlbumRepo) Update(id string, album models.Album) (models.Album, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Album{}, err
	}
	tag, err := r.pool.Exec(context.Background(), `
UPDATE albums SET title = $1, cover_url = $2, release_date = $3, genre = $4, updated_at = now() WHERE id = $5`,
		strings.TrimSpace(album.Title), album.CoverURL, album.ReleaseDate, album.Genre, parsed)
	if err != nil {
		return models.Album{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Album{}, storage.ErrNotFound
	}
	return r.GetByID(id)
}

func (r *AlbumRepo) Delete(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *AlbumRepo) AddTrack(albumID, trackID string) error {
	album, err := parseID(albumID)
	if err != nil {
		return err
	}
	track, err := parseID(trackID)
	if err != nil {
		return err
	}
	var exists bool
	if err := r.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM albums WHERE id = $1)`, album).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return storage.ErrNotFound
	}
	_, err = r.pool.Exec(context.Background(), `INSERT INTO album_tracks (album_id, composition_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, album, track)
	if isForeignKey(err) {
		return storage.ErrNotFound
	}
	return err
}

func (r *AlbumRepo) RemoveTrack(albumID, trackID string) error {
	album, err := parseID(albumID)
	if err != nil {
		return err
	}
	track, err := parseID(trackID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM album_tracks WHERE album_id = $1 AND composition_id = $2`, album, track)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *AlbumRepo) SavedByUser(userID string) ([]string, error) {
	parsed, err := parseID(userID)
	if err != nil {
		return []string{}, nil
	}
	rows, err := r.pool.Query(context.Background(), `SELECT album_id FROM saved_albums WHERE user_id = $1 ORDER BY album_id`, parsed)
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

func (r *AlbumRepo) SaveForUser(userID, albumID string) error {
	user, err := parseID(userID)
	if err != nil {
		return err
	}
	album, err := parseID(albumID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(context.Background(), `INSERT INTO saved_albums (user_id, album_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, user, album)
	if isForeignKey(err) {
		return storage.ErrNotFound
	}
	return err
}

func (r *AlbumRepo) UnsaveForUser(userID, albumID string) error {
	user, err := parseID(userID)
	if err != nil {
		return err
	}
	album, err := parseID(albumID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM saved_albums WHERE user_id = $1 AND album_id = $2`, user, album)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *AlbumRepo) one(where string, arg any) (models.Album, error) {
	rows, err := r.many(where, arg)
	if err != nil {
		return models.Album{}, err
	}
	if len(rows) == 0 {
		return models.Album{}, storage.ErrNotFound
	}
	return rows[0], nil
}

func (r *AlbumRepo) many(suffix string, args ...any) ([]models.Album, error) {
	rows, err := r.pool.Query(context.Background(), `
SELECT a.id, a.title, a.user_id, u.login, COALESCE(a.cover_url, ''), a.release_date, COALESCE(a.genre, ''), a.created_at, a.updated_at
FROM albums a
JOIN users u ON u.id = a.user_id
`+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	albums := []models.Album{}
	for rows.Next() {
		var album models.Album
		var id, userID int
		var release *time.Time
		if err := rows.Scan(&id, &album.Title, &userID, &album.ArtistName, &album.CoverURL, &release, &album.Genre, &album.CreatedAt, &album.UpdatedAt); err != nil {
			return nil, err
		}
		album.ID = strconv.Itoa(id)
		album.ArtistID = strconv.Itoa(userID)
		if release != nil {
			album.ReleaseDate = *release
		}
		album.TrackIDs, err = r.trackIDs(id)
		if err != nil {
			return nil, err
		}
		albums = append(albums, album)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return albums, nil
}

func (r *AlbumRepo) trackIDs(albumID int) ([]string, error) {
	rows, err := r.pool.Query(context.Background(), `SELECT composition_id FROM album_tracks WHERE album_id = $1 ORDER BY composition_id`, albumID)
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

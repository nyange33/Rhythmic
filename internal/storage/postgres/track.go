package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const compositionSelect = `
SELECT c.id, c.name, c.listening, u.login, u.id::text,
       (SELECT COUNT(*) FROM users_likes ul WHERE ul.composition_id = c.id),
       octet_length(c.mp3),
       COALESCE(c.genre, ''), COALESCE(c.cover_url, ''), COALESCE(c.duration, 0), COALESCE(c.album_name, ''),
       COALESCE(c.is_hidden, false),
       COALESCE(c.created_at, TIMESTAMPTZ '2020-01-01')
FROM compositions c
JOIN autors a ON a.id = c.autor_id
JOIN users u ON u.id = a.user_id
`

type TrackRepo struct {
	pool      *pgxpool.Pool
	publicURL string
}

func NewTrackRepo(pool *pgxpool.Pool, publicURL string) *TrackRepo {
	return &TrackRepo{pool: pool, publicURL: strings.TrimRight(publicURL, "/")}
}

func (r *TrackRepo) Create(track models.Track) (models.Track, error) {
	if len(track.Audio) == 0 {
		return models.Track{}, errors.New("audio required")
	}
	userID, err := parseID(track.ArtistID)
	if err != nil {
		return models.Track{}, storage.ErrArtistRequired
	}
	ctx := context.Background()
	var autorID int
	err = r.pool.QueryRow(ctx, `SELECT id FROM autors WHERE user_id = $1 ORDER BY id LIMIT 1`, userID).Scan(&autorID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Track{}, storage.ErrArtistRequired
	}
	if err != nil {
		return models.Track{}, err
	}
	var id int
	err = r.pool.QueryRow(ctx, `
INSERT INTO compositions (autor_id, name, mp3, genre, cover_url, duration, album_name)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id`, autorID, strings.TrimSpace(track.Title), track.Audio, track.Genre, track.CoverURL, track.Duration, track.Album).Scan(&id)
	if err != nil {
		return models.Track{}, err
	}
	return r.GetByID(strconv.Itoa(id))
}

func (r *TrackRepo) GetByID(id string) (models.Track, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Track{}, err
	}
	return r.one(compositionSelect+` WHERE c.id = $1`, parsed)
}

func (r *TrackRepo) GetAll() ([]models.Track, error) {
	return r.many(compositionSelect + ` WHERE c.is_hidden = false ORDER BY c.id`)
}

func (r *TrackRepo) GetByArtistID(artistID string) ([]models.Track, error) {
	parsed, err := parseID(artistID)
	if err != nil {
		return []models.Track{}, nil
	}
	return r.many(compositionSelect+` WHERE u.id = $1 AND c.is_hidden = false ORDER BY c.id`, parsed)
}

func (r *TrackRepo) GetMine(artistID string) ([]models.Track, error) {
	parsed, err := parseID(artistID)
	if err != nil {
		return []models.Track{}, nil
	}
	return r.many(compositionSelect+` WHERE u.id = $1 ORDER BY c.id`, parsed)
}

func (r *TrackRepo) SetHidden(id string, hidden bool) (models.Track, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Track{}, err
	}
	tag, err := r.pool.Exec(context.Background(), `UPDATE compositions SET is_hidden = $2 WHERE id = $1`, parsed, hidden)
	if err != nil {
		return models.Track{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Track{}, storage.ErrNotFound
	}
	return r.GetByID(id)
}

func (r *TrackRepo) Update(id string, track models.Track) (models.Track, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.Track{}, err
	}
	tag, err := r.pool.Exec(context.Background(), `UPDATE compositions SET name = $1, genre = $2, cover_url = $3, duration = $4, album_name = $5 WHERE id = $6`, strings.TrimSpace(track.Title), track.Genre, track.CoverURL, track.Duration, track.Album, parsed)
	if err != nil {
		return models.Track{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Track{}, storage.ErrNotFound
	}
	return r.GetByID(id)
}

func (r *TrackRepo) Delete(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `DELETE FROM compositions WHERE id = $1`, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *TrackRepo) Search(query string) ([]models.Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return r.GetAll()
	}
	pattern := "%" + query + "%"
	return r.many(compositionSelect+` WHERE c.is_hidden = false AND (c.name ILIKE $1 OR u.login ILIKE $1) ORDER BY c.id`, pattern)
}

func (r *TrackRepo) GetByIDs(ids []string) ([]models.Track, error) {
	if len(ids) == 0 {
		return []models.Track{}, nil
	}
	parsed := make([]int32, 0, len(ids))
	for _, id := range ids {
		value, err := parseID(id)
		if err != nil {
			continue
		}
		parsed = append(parsed, int32(value))
	}
	if len(parsed) == 0 {
		return []models.Track{}, nil
	}
	tracks, err := r.many(compositionSelect+` WHERE c.id = ANY($1)`, parsed)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]models.Track, len(tracks))
	for _, track := range tracks {
		byID[track.ID] = track
	}
	ordered := make([]models.Track, 0, len(ids))
	for _, id := range ids {
		if track, ok := byID[id]; ok {
			ordered = append(ordered, track)
		}
	}
	return ordered, nil
}

func (r *TrackRepo) GetByGenre(genre string) ([]models.Track, error) {
	genre = strings.TrimSpace(genre)
	if genre == "" {
		return []models.Track{}, nil
	}
	return r.many(compositionSelect+` WHERE c.is_hidden = false AND c.genre ILIKE $1 ORDER BY c.id`, genre)
}

func (r *TrackRepo) GetPopular(limit int) ([]models.Track, error) {
	if limit <= 0 {
		limit = 10
	}
	return r.many(compositionSelect+` WHERE c.is_hidden = false ORDER BY c.listening DESC, c.id LIMIT $1`, limit)
}

func (r *TrackRepo) IncrementListenCount(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), `UPDATE compositions SET listening = listening + 1 WHERE id = $1`, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *TrackRepo) IncrementLikesCount(id string) error {
	_, err := r.GetByID(id)
	return err
}

func (r *TrackRepo) DecrementLikesCount(id string) error {
	_, err := r.GetByID(id)
	return err
}

func (r *TrackRepo) Audio(id string) ([]byte, error) {
	parsed, err := parseID(id)
	if err != nil {
		return nil, err
	}
	var audio []byte
	err = r.pool.QueryRow(context.Background(), `SELECT mp3 FROM compositions WHERE id = $1`, parsed).Scan(&audio)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return audio, nil
}

func (r *TrackRepo) one(query string, args ...any) (models.Track, error) {
	rows, err := r.many(query, args...)
	if err != nil {
		return models.Track{}, err
	}
	if len(rows) == 0 {
		return models.Track{}, storage.ErrNotFound
	}
	return rows[0], nil
}

func (r *TrackRepo) many(query string, args ...any) ([]models.Track, error) {
	rows, err := r.pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tracks := []models.Track{}
	for rows.Next() {
		var track models.Track
		var id int
		var likes int64
		var size int64
		var storedDuration int
		if err := rows.Scan(&id, &track.Title, &track.ListenCount, &track.Artist, &track.ArtistID, &likes, &size, &track.Genre, &track.CoverURL, &storedDuration, &track.Album, &track.Hidden, &track.CreatedAt); err != nil {
			return nil, err
		}
		track.ID = strconv.Itoa(id)
		track.LikesCount = int(likes)
		track.Duration = storedDuration
		if track.Duration < 1 && size > 0 {
			track.Duration = int(size * 8 / 128000)
			if track.Duration < 1 {
				track.Duration = 1
			}
		}
		track.AudioURL = fmt.Sprintf("%s/api/tracks/%s/audio", r.publicURL, track.ID)
		tracks = append(tracks, track)
	}
	return tracks, rows.Err()
}

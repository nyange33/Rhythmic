package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type demoTrack struct {
	file  string
	title string
}

func SeedDemo(ctx context.Context, pool *pgxpool.Pool, musicDir string) error {
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM compositions`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	var userID int
	err := pool.QueryRow(ctx, insertUserSQL, "королевски 17", secret).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = pool.QueryRow(ctx, `SELECT id FROM users WHERE login = $1`, "королевски 17").Scan(&userID)
	}
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO autors (email, user_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING`, "demo@rhythmic.local", userID); err != nil {
		return err
	}
	var autorID int
	if err := pool.QueryRow(ctx, `SELECT id FROM autors WHERE user_id = $1 ORDER BY id LIMIT 1`, userID).Scan(&autorID); err != nil {
		return err
	}

	tracks := []demoTrack{
		{file: "1.5.mp3", title: "1.5"},
		{file: "sv_moscow.mp3", title: "sv moscow"},
		{file: "sad_lips.mp3", title: "грустные губы"},
		{file: "sad_amber_perfume.mp3", title: "sad amber perfume"},
		{file: "satisfaction.mp3", title: "#satisfaction"},
	}
	for _, track := range tracks {
		audio, err := os.ReadFile(filepath.Join(musicDir, track.file))
		if err != nil || len(audio) == 0 {
			continue
		}
		if _, err := pool.Exec(ctx, `INSERT INTO compositions (autor_id, name, mp3) VALUES ($1, $2, $3)`, autorID, track.title, audio); err != nil {
			return err
		}
	}
	return nil
}

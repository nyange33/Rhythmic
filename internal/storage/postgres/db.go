package postgres

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS users (
id SERIAL PRIMARY KEY,
login VARCHAR(64) UNIQUE NOT NULL,
password_hash BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS autors (
id SERIAL PRIMARY KEY,
email VARCHAR(32) UNIQUE NOT NULL,
user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL
);

CREATE TABLE IF NOT EXISTS compositions (
  id SERIAL PRIMARY KEY,
  autor_id INT REFERENCES autors(id) ON DELETE CASCADE NOT NULL,
  name TEXT NOT NULL,
  listening INT DEFAULT 0,
  mp3 BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS users_likes (
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  composition_id INT REFERENCES compositions(id) ON DELETE CASCADE NOT NULL,
  PRIMARY KEY (user_id, composition_id)
);

CREATE TABLE IF NOT EXISTS playlists (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL
);

CREATE TABLE IF NOT EXISTS compositions_playlists (
  composition_id INT REFERENCES compositions(id) ON DELETE CASCADE NOT NULL,
  playlist_id INT REFERENCES playlists(id) ON DELETE CASCADE NOT NULL,
  PRIMARY KEY (composition_id, playlist_id)
);
`

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if err := ensureDatabase(ctx, dsn); err != nil {
		return nil, err
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	for _, statement := range strings.Split(schemaSQL, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := pool.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return execStatements(ctx, pool, extraSchemaSQL)
}

const extraSchemaSQL = `
ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email)) WHERE email IS NOT NULL AND email <> '';

ALTER TABLE autors ALTER COLUMN email TYPE VARCHAR(255);
ALTER TABLE autors ADD COLUMN IF NOT EXISTS bio TEXT NOT NULL DEFAULT '';
ALTER TABLE autors ADD COLUMN IF NOT EXISTS cover_url TEXT NOT NULL DEFAULT '';
ALTER TABLE autors ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '';

ALTER TABLE compositions ADD COLUMN IF NOT EXISTS genre TEXT NOT NULL DEFAULT '';
ALTER TABLE compositions ADD COLUMN IF NOT EXISTS cover_url TEXT NOT NULL DEFAULT '';
ALTER TABLE compositions ADD COLUMN IF NOT EXISTS duration INT NOT NULL DEFAULT 0;
ALTER TABLE compositions ADD COLUMN IF NOT EXISTS album_name TEXT NOT NULL DEFAULT '';
ALTER TABLE compositions ADD COLUMN IF NOT EXISTS is_hidden BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE compositions ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ;
UPDATE compositions SET created_at = TIMESTAMPTZ '2020-01-01' WHERE created_at IS NULL;
ALTER TABLE compositions ALTER COLUMN created_at SET DEFAULT now();
ALTER TABLE compositions ALTER COLUMN created_at SET NOT NULL;

ALTER TABLE playlists ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE playlists ADD COLUMN IF NOT EXISTS cover_url TEXT NOT NULL DEFAULT '';
ALTER TABLE playlists ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE playlists ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS albums (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  cover_url TEXT NOT NULL DEFAULT '',
  release_date TIMESTAMPTZ,
  genre TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS album_tracks (
  album_id INT REFERENCES albums(id) ON DELETE CASCADE NOT NULL,
  composition_id INT REFERENCES compositions(id) ON DELETE CASCADE NOT NULL,
  PRIMARY KEY (album_id, composition_id)
);

CREATE TABLE IF NOT EXISTS follows (
  id SERIAL PRIMARY KEY,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  artist_user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, artist_user_id)
);

CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS comments (
  id SERIAL PRIMARY KEY,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  composition_id INT REFERENCES compositions(id) ON DELETE CASCADE NOT NULL,
  body TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS listening_history (
  id SERIAL PRIMARY KEY,
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  composition_id INT REFERENCES compositions(id) ON DELETE CASCADE NOT NULL,
  played_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS saved_albums (
  user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  album_id INT REFERENCES albums(id) ON DELETE CASCADE NOT NULL,
  PRIMARY KEY (user_id, album_id)
);
`

func execStatements(ctx context.Context, pool *pgxpool.Pool, sql string) error {
	for _, statement := range strings.Split(sql, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := pool.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func ensureDatabase(ctx context.Context, dsn string) error {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}
	name := cfg.ConnConfig.Database
	if name == "" || name == "postgres" {
		return nil
	}
	if !regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`).MatchString(name) {
		return fmt.Errorf("unsupported database name %q", name)
	}

	admin := cfg.Copy()
	admin.ConnConfig.Database = "postgres"
	pool, err := pgxpool.NewWithConfig(ctx, admin)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = pool.Exec(ctx, `CREATE DATABASE `+name)
	return err
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKey(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const insertUserSQL = `
INSERT INTO users 
(login, password_hash) VALUES
($1, $2)
ON CONFLICT DO NOTHING 
RETURNING id 
`

const authenticateUserSQL = `
SELECT id FROM users 
  WHERE login = $1 AND password_hash = $2
`

const deleteUserSQL = `
DELETE FROM users 
  WHERE id = $1
`

const userSelectSQL = `
SELECT u.id, u.login,
       COALESCE(NULLIF(u.email, ''), a.email, ''),
       COALESCE(u.bio, ''),
       COALESCE(u.avatar_url, ''),
       u.created_at,
       CASE WHEN a.id IS NULL THEN 'listener' ELSE 'artist' END
FROM users u
LEFT JOIN autors a ON a.id = (
  SELECT id FROM autors WHERE user_id = u.id ORDER BY id LIMIT 1
)
`

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) Create(user models.User) (models.User, error) {
	hash, err := hex.DecodeString(user.PasswordHash)
	if err != nil || len(hash) == 0 {
		return models.User{}, errors.New("invalid password hash")
	}
	login := strings.TrimSpace(user.Username)
	ctx := context.Background()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback(ctx)

	var id int
	err = tx.QueryRow(ctx, insertUserSQL, login, hash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, storage.ErrUsernameTaken
	}
	if err != nil {
		return models.User{}, err
	}

	if user.Role == models.RoleArtist {
		email := strings.ToLower(strings.TrimSpace(user.Email))
		if _, err := tx.Exec(ctx, `INSERT INTO autors (email, user_id) VALUES ($1, $2)`, email, id); err != nil {
			if isUnique(err) {
				return models.User{}, storage.ErrEmailTaken
			}
			return models.User{}, err
		}
	}
	if email := strings.ToLower(strings.TrimSpace(user.Email)); email != "" {
		if _, err := tx.Exec(ctx, `UPDATE users SET email = $1 WHERE id = $2`, email, id); err != nil {
			if isUnique(err) {
				return models.User{}, storage.ErrEmailTaken
			}
			return models.User{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return models.User{}, err
	}
	return r.GetByID(strconv.Itoa(id))
}

func (r *UserRepo) Authenticate(login string, passwordHash []byte) (models.User, error) {
	var id int
	err := r.pool.QueryRow(context.Background(), authenticateUserSQL, strings.TrimSpace(login), passwordHash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, storage.ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return r.GetByID(strconv.Itoa(id))
}

func (r *UserRepo) GetByID(id string) (models.User, error) {
	parsed, err := parseID(id)
	if err != nil {
		return models.User{}, err
	}
	return r.scanUser(userSelectSQL+` WHERE u.id = $1`, parsed)
}

func (r *UserRepo) GetByEmail(email string) (models.User, error) {
	return r.scanUser(userSelectSQL+` WHERE lower(u.email) = lower($1) OR lower(a.email) = lower($1)`, strings.TrimSpace(email))
}

func (r *UserRepo) GetByUsername(username string) (models.User, error) {
	return r.scanUser(userSelectSQL+` WHERE u.login = $1`, strings.TrimSpace(username))
}

func (r *UserRepo) Update(user models.User) (models.User, error) {
	id, err := parseID(user.ID)
	if err != nil {
		return models.User{}, err
	}
	tag, err := r.pool.Exec(context.Background(), `UPDATE users SET login = $1, bio = $2, avatar_url = $3 WHERE id = $4`, strings.TrimSpace(user.Username), user.Bio, user.AvatarURL, id)
	if err != nil {
		if isUnique(err) {
			return models.User{}, storage.ErrUsernameTaken
		}
		return models.User{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.User{}, storage.ErrNotFound
	}
	return r.GetByID(user.ID)
}

func (r *UserRepo) Delete(id string) error {
	parsed, err := parseID(id)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(context.Background(), deleteUserSQL, parsed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (r *UserRepo) scanUser(query string, arg any) (models.User, error) {
	var id int
	var user models.User
	err := r.pool.QueryRow(context.Background(), query, arg).Scan(&id, &user.Username, &user.Email, &user.Bio, &user.AvatarURL, &user.CreatedAt, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, storage.ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	user.ID = strconv.Itoa(id)
	return user, nil
}

func parseID(value string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || id <= 0 {
		return 0, storage.ErrNotFound
	}
	return id, nil
}

package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"Rhythmic/internal/models"
	"Rhythmic/internal/storage"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidRole        = errors.New("invalid role")
	ErrEmailTooLong       = errors.New("email must be at most 255 characters")
)

const sessionTTL = 24 * time.Hour

type Service struct {
	users    storage.UserRepository
	sessions storage.SessionRepository
}

func NewService(users storage.UserRepository, sessions storage.SessionRepository) *Service {
	return &Service{users: users, sessions: sessions}
}

func (s *Service) Register(req RegisterRequest) (AuthResponse, error) {
	user, err := s.createUser(req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		return AuthResponse{}, err
	}
	return s.issue(user)
}

func (s *Service) Login(req LoginRequest) (AuthResponse, error) {
	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Email)
	}
	loginName := identifier
	if strings.Contains(identifier, "@") {
		byEmail, err := s.users.GetByEmail(identifier)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return AuthResponse{}, ErrInvalidCredentials
			}
			return AuthResponse{}, err
		}
		loginName = byEmail.Username
	}
	sum := sha256.Sum256([]byte(req.Password))
	user, err := s.users.Authenticate(loginName, sum[:])
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, err
	}
	return s.issue(user)
}

func (s *Service) UserByToken(token string) (models.User, error) {
	session, err := s.sessions.GetByToken(token)
	if err != nil {
		return models.User{}, err
	}
	return s.users.GetByID(session.UserID)
}

func (s *Service) CreateUser(req RegisterRequest) (UserView, error) {
	user, err := s.createUser(req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		return UserView{}, err
	}
	return toView(user), nil
}

func (s *Service) UpdateProfile(id, username, bio string) (UserView, error) {
	username = strings.TrimSpace(username)
	if len([]rune(username)) < 3 || len([]rune(username)) > 32 || len([]rune(bio)) > 1000 {
		return UserView{}, errors.New("invalid profile fields")
	}
	user, err := s.users.GetByID(id)
	if err != nil {
		return UserView{}, err
	}
	user.Username = username
	user.Bio = bio
	updated, err := s.users.Update(user)
	if err != nil {
		return UserView{}, err
	}
	return toView(updated), nil
}

func (s *Service) SetAvatar(id, avatarURL string) (UserView, error) {
	if len(avatarURL) == 0 || len(avatarURL) > 3_000_000 {
		return UserView{}, errors.New("invalid avatar")
	}
	user, err := s.users.GetByID(id)
	if err != nil {
		return UserView{}, err
	}
	user.AvatarURL = avatarURL
	updated, err := s.users.Update(user)
	if err != nil {
		return UserView{}, err
	}
	return toView(updated), nil
}

func (s *Service) Lookup(username string) (UserView, error) {
	user, err := s.users.GetByUsername(username)
	if err != nil {
		return UserView{}, err
	}
	return toView(user), nil
}

func (s *Service) DeleteUser(id string) error {
	return s.users.Delete(id)
}

func (s *Service) createUser(username, email, password, role string) (models.User, error) {
	if role == "" {
		role = models.RoleListener
	}
	if !models.ValidRole(role) {
		return models.User{}, ErrInvalidRole
	}

	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))
	if role == models.RoleArtist && (email == "" || len([]rune(email)) > 255) {
		return models.User{}, ErrEmailTooLong
	}
	if len([]rune(email)) > 255 {
		return models.User{}, ErrEmailTooLong
	}
	sum := sha256.Sum256([]byte(password))
	return s.users.Create(models.User{
		Username:     username,
		Email:        email,
		PasswordHash: hex.EncodeToString(sum[:]),
		Role:         role,
	})
}

func (s *Service) issue(user models.User) (AuthResponse, error) {
	token, err := newToken()
	if err != nil {
		return AuthResponse{}, err
	}
	now := time.Now().UTC()
	if err := s.sessions.Create(models.Session{
		Token:     token,
		UserID:    user.ID,
		ExpiresAt: now.Add(sessionTTL),
		CreatedAt: now,
	}); err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{Token: token, User: toView(user)}, nil
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func toView(user models.User) UserView {
	created := ""
	if !user.CreatedAt.IsZero() {
		created = user.CreatedAt.Format(time.RFC3339)
	}
	return UserView{
		ID:        user.ID,
		Username:  user.Username,
		Bio:       user.Bio,
		Email:     user.Email,
		Role:      user.Role,
		AvatarURL: user.AvatarURL,
		CreatedAt: created,
	}
}

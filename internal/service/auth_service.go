package service

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/security"
)

// AuthService handles registration and authentication.
type AuthService struct {
	db    *sql.DB
	users *repository.UserRepository
	jwt   *security.JWTManager
	log   *logrus.Logger
}

// NewAuthService constructs an AuthService.
func NewAuthService(db *sql.DB, users *repository.UserRepository, jwt *security.JWTManager, log *logrus.Logger) *AuthService {
	return &AuthService{db: db, users: users, jwt: jwt, log: log}
}

// Register creates a new user with a unique username/email and returns a token.
func (s *AuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperr.BadRequest(err.Error())
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, apperr.Internal("failed to hash password")
	}

	user := &models.User{
		Username:     strings.TrimSpace(req.Username),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: hash,
	}
	created, err := s.users.Create(s.db, user)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, apperr.Conflict("username or email already in use")
		}
		s.log.WithError(err).Error("create user failed")
		return nil, apperr.Internal("failed to create user")
	}

	token, err := s.jwt.Generate(created.ID)
	if err != nil {
		return nil, apperr.Internal("failed to issue token")
	}
	s.log.WithField("user_id", created.ID).Info("user registered")
	return &models.AuthResponse{Token: token, User: *created}, nil
}

// Login authenticates a user and returns a JWT valid for 24 hours.
func (s *AuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperr.BadRequest(err.Error())
	}

	user, err := s.users.GetByEmail(s.db, strings.TrimSpace(req.Email))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.Unauthorized("invalid credentials")
		}
		s.log.WithError(err).Error("login lookup failed")
		return nil, apperr.Internal("login failed")
	}

	if !security.CheckPassword(user.PasswordHash, req.Password) {
		return nil, apperr.Unauthorized("invalid credentials")
	}

	token, err := s.jwt.Generate(user.ID)
	if err != nil {
		return nil, apperr.Internal("failed to issue token")
	}
	s.log.WithField("user_id", user.ID).Info("user logged in")
	return &models.AuthResponse{Token: token, User: *user}, nil
}

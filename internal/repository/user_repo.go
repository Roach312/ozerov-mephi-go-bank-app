package repository

import (
	"database/sql"
	"errors"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// UserRepository encapsulates SQL access to the users table.
type UserRepository struct{}

// NewUserRepository constructs a UserRepository.
func NewUserRepository() *UserRepository { return &UserRepository{} }

// Create inserts a new user and returns the generated record.
func (r *UserRepository) Create(q DBTX, u *models.User) (*models.User, error) {
	const query = `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`
	err := q.QueryRow(query, u.Username, u.Email, u.PasswordHash).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return u, nil
}

// GetByEmail fetches a user by email address.
func (r *UserRepository) GetByEmail(q DBTX, email string) (*models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, created_at
		FROM users WHERE email = $1`
	u := &models.User{}
	err := q.QueryRow(query, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetByID fetches a user by primary key.
func (r *UserRepository) GetByID(q DBTX, id int64) (*models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, created_at
		FROM users WHERE id = $1`
	u := &models.User{}
	err := q.QueryRow(query, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

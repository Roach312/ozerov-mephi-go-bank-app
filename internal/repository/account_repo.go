package repository

import (
	"database/sql"
	"errors"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// AccountRepository encapsulates SQL access to the accounts table.
type AccountRepository struct{}

// NewAccountRepository constructs an AccountRepository.
func NewAccountRepository() *AccountRepository { return &AccountRepository{} }

// Create opens a new RUB account for a user.
func (r *AccountRepository) Create(q DBTX, userID int64) (*models.Account, error) {
	const query = `
		INSERT INTO accounts (user_id, currency)
		VALUES ($1, $2)
		RETURNING id, user_id, balance, currency, created_at`
	a := &models.Account{}
	err := q.QueryRow(query, userID, models.CurrencyRUB).
		Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// GetByID fetches an account by primary key.
func (r *AccountRepository) GetByID(q DBTX, id int64) (*models.Account, error) {
	const query = `
		SELECT id, user_id, balance, currency, created_at
		FROM accounts WHERE id = $1`
	return scanAccount(q.QueryRow(query, id))
}

// GetByIDForUpdate fetches an account and locks the row for the transaction.
func (r *AccountRepository) GetByIDForUpdate(q DBTX, id int64) (*models.Account, error) {
	const query = `
		SELECT id, user_id, balance, currency, created_at
		FROM accounts WHERE id = $1 FOR UPDATE`
	return scanAccount(q.QueryRow(query, id))
}

// ListByUser returns all accounts owned by a user.
func (r *AccountRepository) ListByUser(q DBTX, userID int64) ([]models.Account, error) {
	const query = `
		SELECT id, user_id, balance, currency, created_at
		FROM accounts WHERE user_id = $1 ORDER BY id`
	rows, err := q.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

// UpdateBalance overwrites an account balance.
func (r *AccountRepository) UpdateBalance(q DBTX, id int64, balance float64) error {
	const query = `UPDATE accounts SET balance = $1 WHERE id = $2`
	_, err := q.Exec(query, balance, id)
	return err
}

// TotalBalanceByUser returns the sum of all account balances for a user.
func (r *AccountRepository) TotalBalanceByUser(q DBTX, userID int64) (float64, error) {
	const query = `SELECT COALESCE(SUM(balance), 0) FROM accounts WHERE user_id = $1`
	var total float64
	if err := q.QueryRow(query, userID).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func scanAccount(row *sql.Row) (*models.Account, error) {
	a := &models.Account{}
	err := row.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

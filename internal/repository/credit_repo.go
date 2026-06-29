package repository

import (
	"database/sql"
	"errors"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// CreditRepository encapsulates SQL access to the credits table.
type CreditRepository struct{}

// NewCreditRepository constructs a CreditRepository.
func NewCreditRepository() *CreditRepository { return &CreditRepository{} }

// Create stores a new credit and returns the generated record.
func (r *CreditRepository) Create(q DBTX, c *models.Credit) (*models.Credit, error) {
	const query = `
		INSERT INTO credits (user_id, account_id, principal, rate, term_months, monthly_payment, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`
	err := q.QueryRow(query,
		c.UserID, c.AccountID, c.Principal, c.Rate, c.TermMonths, c.MonthlyPayment, c.Status,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetByID fetches a credit by primary key.
func (r *CreditRepository) GetByID(q DBTX, id int64) (*models.Credit, error) {
	const query = `
		SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at
		FROM credits WHERE id = $1`
	c := &models.Credit{}
	err := q.QueryRow(query, id).Scan(
		&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate,
		&c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListByUser returns all credits for a user.
func (r *CreditRepository) ListByUser(q DBTX, userID int64) ([]models.Credit, error) {
	const query = `
		SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at
		FROM credits WHERE user_id = $1 ORDER BY id`
	rows, err := q.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate,
			&c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

// UpdateStatus changes a credit's status (e.g. active -> closed).
func (r *CreditRepository) UpdateStatus(q DBTX, id int64, status string) error {
	const query = `UPDATE credits SET status = $1 WHERE id = $2`
	_, err := q.Exec(query, status, id)
	return err
}

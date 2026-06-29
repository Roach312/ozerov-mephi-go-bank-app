package models

import (
	"errors"
	"time"
)

// Credit statuses.
const (
	CreditActive = "active"
	CreditClosed = "closed"
)

// Credit represents a row in the credits table.
type Credit struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	AccountID      int64     `json:"account_id"`
	Principal      float64   `json:"principal"`
	Rate           float64   `json:"rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreditRequest is the payload for POST /credits.
type CreditRequest struct {
	AccountID  int64   `json:"account_id"`
	Amount     float64 `json:"amount"`
	TermMonths int     `json:"term_months"`
}

// Validate checks the credit application payload.
func (r CreditRequest) Validate() error {
	if r.AccountID <= 0 {
		return errors.New("account_id is required")
	}
	if r.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	if r.TermMonths < 1 || r.TermMonths > 360 {
		return errors.New("term_months must be between 1 and 360")
	}
	return nil
}

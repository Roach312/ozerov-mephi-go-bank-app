package models

import (
	"errors"
	"time"
)

// CurrencyRUB is the only supported currency.
const CurrencyRUB = "RUB"

// Account represents a row in the accounts table.
type Account struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

// AmountRequest is used for deposit/withdraw operations.
type AmountRequest struct {
	Amount float64 `json:"amount"`
}

// Validate ensures the amount is positive.
func (r AmountRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}

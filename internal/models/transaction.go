package models

import (
	"errors"
	"time"
)

// Transaction types.
const (
	TxDeposit       = "deposit"
	TxWithdraw      = "withdraw"
	TxTransferOut   = "transfer_out"
	TxTransferIn    = "transfer_in"
	TxCreditIssue   = "credit_issue"
	TxCreditPayment = "credit_payment"
	TxPenalty       = "penalty"
	TxCardPayment   = "card_payment"
)

// Transaction represents a row in the transactions table.
type Transaction struct {
	ID          int64     `json:"id"`
	AccountID   int64     `json:"account_id"`
	ToAccountID *int64    `json:"to_account_id,omitempty"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// TransferRequest is the payload for POST /transfer.
type TransferRequest struct {
	FromAccountID int64   `json:"from_account_id"`
	ToAccountID   int64   `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

// Validate checks the transfer payload.
func (r TransferRequest) Validate() error {
	if r.FromAccountID <= 0 || r.ToAccountID <= 0 {
		return errors.New("from_account_id and to_account_id are required")
	}
	if r.FromAccountID == r.ToAccountID {
		return errors.New("cannot transfer to the same account")
	}
	if r.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}

package models

import (
	"errors"
	"time"
)

// Card is the API representation of a card. Number/Expiry are only populated
// (decrypted) when the authenticated owner views their own cards.
type Card struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"account_id"`
	Number    string    `json:"number,omitempty"`
	Expiry    string    `json:"expiry,omitempty"`
	CVV       string    `json:"cvv,omitempty"` // only returned once, at issuance
	CreatedAt time.Time `json:"created_at"`
}

// CardRecord mirrors the encrypted storage columns of the cards table.
type CardRecord struct {
	ID         int64
	AccountID  int64
	NumberEnc  string
	ExpiryEnc  string
	CVVHash    string
	NumberHMAC string
	CreatedAt  time.Time
}

// IssueCardRequest is the payload for POST /cards.
type IssueCardRequest struct {
	AccountID int64 `json:"account_id"`
}

// Validate checks the issue-card payload.
func (r IssueCardRequest) Validate() error {
	if r.AccountID <= 0 {
		return errors.New("account_id is required")
	}
	return nil
}

// CardPaymentRequest is the payload for POST /cards/{cardId}/pay.
type CardPaymentRequest struct {
	Amount      float64 `json:"amount"`
	CVV         string  `json:"cvv"`
	Description string  `json:"description"`
}

// Validate checks the card-payment payload.
func (r CardPaymentRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	if len(r.CVV) != 3 {
		return errors.New("cvv must be 3 digits")
	}
	return nil
}

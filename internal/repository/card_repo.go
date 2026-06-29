package repository

import (
	"database/sql"
	"errors"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// CardRepository encapsulates SQL access to the cards table.
type CardRepository struct{}

// NewCardRepository constructs a CardRepository.
func NewCardRepository() *CardRepository { return &CardRepository{} }

// Create stores an encrypted card record.
func (r *CardRepository) Create(q DBTX, c *models.CardRecord) (*models.CardRecord, error) {
	const query = `
		INSERT INTO cards (account_id, number_enc, expiry_enc, cvv_hash, number_hmac)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	err := q.QueryRow(query, c.AccountID, c.NumberEnc, c.ExpiryEnc, c.CVVHash, c.NumberHMAC).
		Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetByID fetches a single encrypted card record.
func (r *CardRepository) GetByID(q DBTX, id int64) (*models.CardRecord, error) {
	const query = `
		SELECT id, account_id, number_enc, expiry_enc, cvv_hash, number_hmac, created_at
		FROM cards WHERE id = $1`
	c := &models.CardRecord{}
	err := q.QueryRow(query, id).Scan(
		&c.ID, &c.AccountID, &c.NumberEnc, &c.ExpiryEnc, &c.CVVHash, &c.NumberHMAC, &c.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListByUser returns every encrypted card belonging to the user's accounts.
func (r *CardRepository) ListByUser(q DBTX, userID int64) ([]models.CardRecord, error) {
	const query = `
		SELECT c.id, c.account_id, c.number_enc, c.expiry_enc, c.cvv_hash, c.number_hmac, c.created_at
		FROM cards c
		JOIN accounts a ON a.id = c.account_id
		WHERE a.user_id = $1
		ORDER BY c.id`
	rows, err := q.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.CardRecord
	for rows.Next() {
		var c models.CardRecord
		if err := rows.Scan(
			&c.ID, &c.AccountID, &c.NumberEnc, &c.ExpiryEnc, &c.CVVHash, &c.NumberHMAC, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

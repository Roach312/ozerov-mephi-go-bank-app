package repository

import (
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// TransactionRepository encapsulates SQL access to the transactions table.
type TransactionRepository struct{}

// NewTransactionRepository constructs a TransactionRepository.
func NewTransactionRepository() *TransactionRepository { return &TransactionRepository{} }

// Create records a transaction row.
func (r *TransactionRepository) Create(q DBTX, t *models.Transaction) (*models.Transaction, error) {
	const query = `
		INSERT INTO transactions (account_id, to_account_id, amount, type, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	err := q.QueryRow(query, t.AccountID, t.ToAccountID, t.Amount, t.Type, t.Description).
		Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ListByUser returns recent transactions across all of a user's accounts.
func (r *TransactionRepository) ListByUser(q DBTX, userID int64, limit int) ([]models.Transaction, error) {
	const query = `
		SELECT t.id, t.account_id, t.to_account_id, t.amount, t.type, t.description, t.created_at
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT $2`
	rows, err := q.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(
			&t.ID, &t.AccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

// MonthlyStats aggregates income and expense per calendar month for a user.
func (r *TransactionRepository) MonthlyStats(q DBTX, userID int64) ([]models.MonthlyStat, error) {
	const query = `
		SELECT to_char(t.created_at, 'YYYY-MM') AS month,
		       COALESCE(SUM(CASE WHEN t.type IN ('deposit','transfer_in','credit_issue')
		                         THEN t.amount ELSE 0 END), 0) AS income,
		       COALESCE(SUM(CASE WHEN t.type IN ('withdraw','transfer_out','credit_payment','penalty','card_payment')
		                         THEN t.amount ELSE 0 END), 0) AS expense
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1
		GROUP BY month
		ORDER BY month`
	rows, err := q.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.MonthlyStat
	for rows.Next() {
		var s models.MonthlyStat
		if err := rows.Scan(&s.Month, &s.Income, &s.Expense); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

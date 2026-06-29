package repository

import (
	"time"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// ScheduleRepository encapsulates SQL access to the payment_schedules table.
type ScheduleRepository struct{}

// NewScheduleRepository constructs a ScheduleRepository.
func NewScheduleRepository() *ScheduleRepository { return &ScheduleRepository{} }

// BulkCreate inserts a full payment schedule for a credit.
func (r *ScheduleRepository) BulkCreate(q DBTX, schedules []models.PaymentSchedule) error {
	const query = `
		INSERT INTO payment_schedules
			(credit_id, payment_no, due_date, amount, principal_part, interest_part)
		VALUES ($1, $2, $3, $4, $5, $6)`
	for _, s := range schedules {
		if _, err := q.Exec(query,
			s.CreditID, s.PaymentNo, s.DueDate, s.Amount, s.PrincipalPart, s.InterestPart,
		); err != nil {
			return err
		}
	}
	return nil
}

// ListByCredit returns the full schedule for a credit ordered by payment number.
func (r *ScheduleRepository) ListByCredit(q DBTX, creditID int64) ([]models.PaymentSchedule, error) {
	const query = `
		SELECT id, credit_id, payment_no, due_date, amount, principal_part, interest_part, penalty, paid, paid_at
		FROM payment_schedules WHERE credit_id = $1 ORDER BY payment_no`
	rows, err := q.Query(query, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

// ListDueUnpaid returns unpaid payments due on or before the given time, joined
// with the owning account and user email so the scheduler can act on them.
func (r *ScheduleRepository) ListDueUnpaid(q DBTX, before time.Time) ([]models.DuePayment, error) {
	const query = `
		SELECT s.id, s.credit_id, c.account_id, u.email, s.amount, s.penalty
		FROM payment_schedules s
		JOIN credits c ON c.id = s.credit_id
		JOIN users u ON u.id = c.user_id
		WHERE s.paid = FALSE AND s.due_date <= $1
		ORDER BY s.due_date`
	rows, err := q.Query(query, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var due []models.DuePayment
	for rows.Next() {
		var d models.DuePayment
		if err := rows.Scan(&d.ScheduleID, &d.CreditID, &d.AccountID, &d.UserEmail, &d.Amount, &d.Penalty); err != nil {
			return nil, err
		}
		due = append(due, d)
	}
	return due, rows.Err()
}

// MarkPaid flags a schedule entry as settled.
func (r *ScheduleRepository) MarkPaid(q DBTX, id int64, paidAt time.Time) error {
	const query = `UPDATE payment_schedules SET paid = TRUE, paid_at = $1 WHERE id = $2`
	_, err := q.Exec(query, paidAt, id)
	return err
}

// AddPenalty raises both the penalty column and the outstanding amount.
func (r *ScheduleRepository) AddPenalty(q DBTX, id int64, penalty float64) error {
	const query = `
		UPDATE payment_schedules
		SET penalty = penalty + $1, amount = amount + $1
		WHERE id = $2`
	_, err := q.Exec(query, penalty, id)
	return err
}

// UpcomingOutflowByUser sums unpaid scheduled payments due within the window
// for a specific account's credits.
func (r *ScheduleRepository) UpcomingOutflowByAccount(q DBTX, accountID int64, until time.Time) (float64, error) {
	const query = `
		SELECT COALESCE(SUM(s.amount), 0)
		FROM payment_schedules s
		JOIN credits c ON c.id = s.credit_id
		WHERE c.account_id = $1 AND s.paid = FALSE AND s.due_date <= $2`
	var total float64
	if err := q.QueryRow(query, accountID, until).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

// CountUnpaidByCredit returns the number of unpaid installments for a credit.
func (r *ScheduleRepository) CountUnpaidByCredit(q DBTX, creditID int64) (int, error) {
	const query = `SELECT COUNT(*) FROM payment_schedules WHERE credit_id = $1 AND paid = FALSE`
	var n int
	if err := q.QueryRow(query, creditID).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// OutstandingByUser returns the remaining unpaid amount across all user credits.
func (r *ScheduleRepository) OutstandingByUser(q DBTX, userID int64) (float64, int, error) {
	const query = `
		SELECT COALESCE(SUM(s.amount), 0),
		       COUNT(*) FILTER (WHERE s.due_date < now())
		FROM payment_schedules s
		JOIN credits c ON c.id = s.credit_id
		WHERE c.user_id = $1 AND s.paid = FALSE`
	var total float64
	var overdue int
	if err := q.QueryRow(query, userID).Scan(&total, &overdue); err != nil {
		return 0, 0, err
	}
	return total, overdue, nil
}

func scanSchedules(rows interface {
	Next() bool
	Scan(...interface{}) error
	Err() error
}) ([]models.PaymentSchedule, error) {
	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(
			&s.ID, &s.CreditID, &s.PaymentNo, &s.DueDate, &s.Amount,
			&s.PrincipalPart, &s.InterestPart, &s.Penalty, &s.Paid, &s.PaidAt,
		); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

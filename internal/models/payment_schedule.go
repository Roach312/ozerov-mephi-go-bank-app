package models

import "time"

// PaymentSchedule represents a row in the payment_schedules table.
type PaymentSchedule struct {
	ID            int64      `json:"id"`
	CreditID      int64      `json:"credit_id"`
	PaymentNo     int        `json:"payment_no"`
	DueDate       time.Time  `json:"due_date"`
	Amount        float64    `json:"amount"`
	PrincipalPart float64    `json:"principal_part"`
	InterestPart  float64    `json:"interest_part"`
	Penalty       float64    `json:"penalty"`
	Paid          bool       `json:"paid"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
}

// DuePayment is a schedule row joined with credit/owner data, used by the
// scheduler to debit the correct account and notify the right user.
type DuePayment struct {
	ScheduleID int64
	CreditID   int64
	AccountID  int64
	UserEmail  string
	Amount     float64
	Penalty    float64
}

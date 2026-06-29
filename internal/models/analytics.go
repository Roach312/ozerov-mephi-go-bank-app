package models

// MonthlyStat aggregates income and expense for a single calendar month.
type MonthlyStat struct {
	Month   string  `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

// CreditLoad summarizes a user's outstanding credit obligations.
type CreditLoad struct {
	ActiveCredits      int     `json:"active_credits"`
	TotalDebt          float64 `json:"total_debt"`
	MonthlyObligations float64 `json:"monthly_obligations"`
	OverduePayments    int     `json:"overdue_payments"`
}

// Analytics is the aggregate response for GET /analytics.
type Analytics struct {
	TotalBalance float64       `json:"total_balance"`
	Monthly      []MonthlyStat `json:"monthly"`
	CreditLoad   CreditLoad    `json:"credit_load"`
}

// BalancePrediction is the response for GET /accounts/{accountId}/predict.
type BalancePrediction struct {
	AccountID      int64   `json:"account_id"`
	CurrentBalance float64 `json:"current_balance"`
	Days           int     `json:"days"`
	ScheduledOut   float64 `json:"scheduled_outflow"`
	PredictedBalance float64 `json:"predicted_balance"`
}

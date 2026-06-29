package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
)

// AnalyticsService computes financial statistics and balance forecasts.
type AnalyticsService struct {
	db              *sql.DB
	accounts        *repository.AccountRepository
	txRepo          *repository.TransactionRepository
	schedules       *repository.ScheduleRepository
	credits         *repository.CreditRepository
	maxForecastDays int
	log             *logrus.Logger
}

// NewAnalyticsService constructs an AnalyticsService.
func NewAnalyticsService(db *sql.DB, accounts *repository.AccountRepository, txRepo *repository.TransactionRepository, schedules *repository.ScheduleRepository, credits *repository.CreditRepository, maxForecastDays int, log *logrus.Logger) *AnalyticsService {
	return &AnalyticsService{
		db:              db,
		accounts:        accounts,
		txRepo:          txRepo,
		schedules:       schedules,
		credits:         credits,
		maxForecastDays: maxForecastDays,
		log:             log,
	}
}

// GetAnalytics returns income/expense statistics and credit-load metrics.
func (s *AnalyticsService) GetAnalytics(userID int64) (*models.Analytics, error) {
	totalBalance, err := s.accounts.TotalBalanceByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to compute total balance")
	}

	monthly, err := s.txRepo.MonthlyStats(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to compute monthly stats")
	}

	outstanding, overdue, err := s.schedules.OutstandingByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to compute credit load")
	}

	credits, err := s.credits.ListByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to load credits")
	}

	activeCredits := 0
	monthlyObligations := 0.0
	for _, c := range credits {
		if c.Status == models.CreditActive {
			activeCredits++
			monthlyObligations += c.MonthlyPayment
		}
	}

	return &models.Analytics{
		TotalBalance: round2(totalBalance),
		Monthly:      monthly,
		CreditLoad: models.CreditLoad{
			ActiveCredits:      activeCredits,
			TotalDebt:          round2(outstanding),
			MonthlyObligations: round2(monthlyObligations),
			OverduePayments:    overdue,
		},
	}, nil
}

// PredictBalance projects the account balance N days ahead, subtracting any
// scheduled credit payments due within the window.
func (s *AnalyticsService) PredictBalance(userID, accountID, days int64) (*models.BalancePrediction, error) {
	d := int(days)
	if d < 1 {
		return nil, apperr.BadRequest("days must be at least 1")
	}
	if d > s.maxForecastDays {
		return nil, apperr.BadRequest("days exceeds the maximum forecast window")
	}

	acc, err := s.accounts.GetByID(s.db, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound("account not found")
		}
		return nil, apperr.Internal("failed to load account")
	}
	if acc.UserID != userID {
		return nil, apperr.Forbidden("you do not own this account")
	}

	until := time.Now().AddDate(0, 0, d)
	outflow, err := s.schedules.UpcomingOutflowByAccount(s.db, accountID, until)
	if err != nil {
		return nil, apperr.Internal("failed to compute scheduled outflow")
	}

	return &models.BalancePrediction{
		AccountID:        accountID,
		CurrentBalance:   round2(acc.Balance),
		Days:             d,
		ScheduledOut:     round2(outflow),
		PredictedBalance: round2(acc.Balance - outflow),
	}, nil
}

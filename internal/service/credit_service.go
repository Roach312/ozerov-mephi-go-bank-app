package service

import (
	"database/sql"
	"errors"
	"math"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
)

// CreditService handles credit issuance and payment schedules.
type CreditService struct {
	db        *sql.DB
	credits   *repository.CreditRepository
	schedules *repository.ScheduleRepository
	accounts  *repository.AccountRepository
	txRepo    *repository.TransactionRepository
	cbr       *CBRService
	log       *logrus.Logger
}

// NewCreditService constructs a CreditService.
func NewCreditService(db *sql.DB, credits *repository.CreditRepository, schedules *repository.ScheduleRepository, accounts *repository.AccountRepository, txRepo *repository.TransactionRepository, cbr *CBRService, log *logrus.Logger) *CreditService {
	return &CreditService{
		db:        db,
		credits:   credits,
		schedules: schedules,
		accounts:  accounts,
		txRepo:    txRepo,
		cbr:       cbr,
		log:       log,
	}
}

// Create issues a credit: it computes the annuity payment from the CBR-derived
// rate, disburses the principal to the account, and builds the payment schedule.
func (s *CreditService) Create(userID int64, req models.CreditRequest) (*models.Credit, []models.PaymentSchedule, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, apperr.BadRequest(err.Error())
	}

	rate := s.cbr.GetKeyRate()
	monthly := annuityPayment(req.Amount, rate, req.TermMonths)

	var credit *models.Credit
	var schedule []models.PaymentSchedule

	err := repository.RunInTx(s.db, func(tx *sql.Tx) error {
		acc, err := s.accounts.GetByIDForUpdate(tx, req.AccountID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound("account not found")
			}
			return apperr.Internal("failed to load account")
		}
		if acc.UserID != userID {
			return apperr.Forbidden("you do not own this account")
		}

		created, err := s.credits.Create(tx, &models.Credit{
			UserID:         userID,
			AccountID:      req.AccountID,
			Principal:      req.Amount,
			Rate:           round2(rate),
			TermMonths:     req.TermMonths,
			MonthlyPayment: monthly,
			Status:         models.CreditActive,
		})
		if err != nil {
			return apperr.Internal("failed to create credit")
		}

		if err := s.accounts.UpdateBalance(tx, acc.ID, acc.Balance+req.Amount); err != nil {
			return apperr.Internal("failed to disburse credit")
		}
		if _, err := s.txRepo.Create(tx, &models.Transaction{
			AccountID:   acc.ID,
			Amount:      req.Amount,
			Type:        models.TxCreditIssue,
			Description: "credit disbursement",
		}); err != nil {
			return apperr.Internal("failed to record disbursement")
		}

		schedule = buildSchedule(created.ID, req.Amount, rate, req.TermMonths, monthly, created.CreatedAt)
		if err := s.schedules.BulkCreate(tx, schedule); err != nil {
			return apperr.Internal("failed to create payment schedule")
		}

		credit = created
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	s.log.WithFields(logrus.Fields{"credit_id": credit.ID, "rate": credit.Rate}).Info("credit issued")
	return credit, schedule, nil
}

// Schedule returns the full payment schedule for the user's credit.
func (s *CreditService) Schedule(userID, creditID int64) ([]models.PaymentSchedule, error) {
	credit, err := s.credits.GetByID(s.db, creditID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound("credit not found")
		}
		return nil, apperr.Internal("failed to load credit")
	}
	if credit.UserID != userID {
		return nil, apperr.Forbidden("you do not own this credit")
	}
	schedule, err := s.schedules.ListByCredit(s.db, creditID)
	if err != nil {
		return nil, apperr.Internal("failed to load schedule")
	}
	return schedule, nil
}

// List returns all credits owned by the user.
func (s *CreditService) List(userID int64) ([]models.Credit, error) {
	credits, err := s.credits.ListByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to list credits")
	}
	return credits, nil
}

// annuityPayment computes the fixed monthly payment for an annuity loan.
func annuityPayment(principal, annualRatePct float64, months int) float64 {
	r := annualRatePct / 100 / 12
	if r == 0 {
		return round2(principal / float64(months))
	}
	pow := math.Pow(1+r, float64(months))
	return round2(principal * (r * pow) / (pow - 1))
}

// buildSchedule produces the per-month principal/interest breakdown.
func buildSchedule(creditID int64, principal, annualRatePct float64, months int, payment float64, start time.Time) []models.PaymentSchedule {
	r := annualRatePct / 100 / 12
	balance := principal
	schedule := make([]models.PaymentSchedule, 0, months)

	for i := 1; i <= months; i++ {
		interest := round2(balance * r)
		principalPart := round2(payment - interest)
		amount := payment

		if i == months {
			// Final installment clears any rounding remainder.
			principalPart = round2(balance)
			amount = round2(balance + interest)
		}

		balance = round2(balance - principalPart)
		if balance < 0 {
			balance = 0
		}

		schedule = append(schedule, models.PaymentSchedule{
			CreditID:      creditID,
			PaymentNo:     i,
			DueDate:       start.AddDate(0, i, 0),
			Amount:        round2(amount),
			PrincipalPart: principalPart,
			InterestPart:  interest,
		})
	}
	return schedule
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

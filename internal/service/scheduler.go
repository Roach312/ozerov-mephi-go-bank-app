package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
)

// Scheduler periodically settles due credit payments, applying penalties when
// an account lacks sufficient funds.
type Scheduler struct {
	db          *sql.DB
	schedules   *repository.ScheduleRepository
	accounts    *repository.AccountRepository
	credits     *repository.CreditRepository
	txRepo      *repository.TransactionRepository
	email       *EmailService
	interval    time.Duration
	penaltyRate float64
	log         *logrus.Logger
}

// NewScheduler constructs a Scheduler.
func NewScheduler(db *sql.DB, schedules *repository.ScheduleRepository, accounts *repository.AccountRepository, credits *repository.CreditRepository, txRepo *repository.TransactionRepository, email *EmailService, interval time.Duration, penaltyRate float64, log *logrus.Logger) *Scheduler {
	return &Scheduler{
		db:          db,
		schedules:   schedules,
		accounts:    accounts,
		credits:     credits,
		txRepo:      txRepo,
		email:       email,
		interval:    interval,
		penaltyRate: penaltyRate,
		log:         log,
	}
}

// Start launches the scheduler loop in a goroutine until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		s.log.WithField("interval", s.interval.String()).Info("payment scheduler started")
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		s.ProcessDuePayments()
		for {
			select {
			case <-ctx.Done():
				s.log.Info("payment scheduler stopped")
				return
			case <-ticker.C:
				s.ProcessDuePayments()
			}
		}
	}()
}

// ProcessDuePayments settles all unpaid installments whose due date has passed.
func (s *Scheduler) ProcessDuePayments() {
	due, err := s.schedules.ListDueUnpaid(s.db, time.Now())
	if err != nil {
		s.log.WithError(err).Error("failed to list due payments")
		return
	}
	if len(due) == 0 {
		return
	}
	s.log.WithField("count", len(due)).Info("processing due credit payments")
	for _, d := range due {
		s.processOne(d)
	}
}

func (s *Scheduler) processOne(d models.DuePayment) {
	paid := false
	var penalty float64

	err := repository.RunInTx(s.db, func(tx *sql.Tx) error {
		acc, err := s.accounts.GetByIDForUpdate(tx, d.AccountID)
		if err != nil {
			return err
		}

		if acc.Balance >= d.Amount {
			if err := s.accounts.UpdateBalance(tx, acc.ID, acc.Balance-d.Amount); err != nil {
				return err
			}
			if _, err := s.txRepo.Create(tx, &models.Transaction{
				AccountID:   acc.ID,
				Amount:      d.Amount,
				Type:        models.TxCreditPayment,
				Description: "scheduled credit payment",
			}); err != nil {
				return err
			}
			if err := s.schedules.MarkPaid(tx, d.ScheduleID, time.Now()); err != nil {
				return err
			}
			paid = true
			return nil
		}

		// Insufficient funds: add a 10% penalty to the outstanding installment.
		penalty = round2(d.Amount * s.penaltyRate)
		if err := s.schedules.AddPenalty(tx, d.ScheduleID, penalty); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		s.log.WithError(err).WithField("schedule_id", d.ScheduleID).Error("failed to process payment")
		return
	}

	if paid {
		s.log.WithField("schedule_id", d.ScheduleID).Info("credit payment collected")
		if d.UserEmail != "" {
			_ = s.email.SendPaymentNotification(d.UserEmail, d.Amount)
		}
		s.maybeCloseCredit(d.CreditID)
		return
	}

	s.log.WithFields(logrus.Fields{
		"schedule_id": d.ScheduleID,
		"penalty":     penalty,
	}).Warn("insufficient funds, penalty applied")
	if d.UserEmail != "" {
		_ = s.email.SendOverdueNotification(d.UserEmail, d.Amount, penalty)
	}
}

// maybeCloseCredit marks a credit as closed once all installments are paid.
func (s *Scheduler) maybeCloseCredit(creditID int64) {
	remaining, err := s.schedules.CountUnpaidByCredit(s.db, creditID)
	if err != nil {
		s.log.WithError(err).Error("failed to count unpaid installments")
		return
	}
	if remaining == 0 {
		if err := s.credits.UpdateStatus(s.db, creditID, models.CreditClosed); err != nil {
			s.log.WithError(err).Error("failed to close credit")
			return
		}
		s.log.WithField("credit_id", creditID).Info("credit fully repaid and closed")
	}
}

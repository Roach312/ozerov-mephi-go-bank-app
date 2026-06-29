package service

import (
	"database/sql"
	"errors"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
)

// AccountService manages bank accounts and single-account balance operations.
type AccountService struct {
	db       *sql.DB
	accounts *repository.AccountRepository
	txRepo   *repository.TransactionRepository
	log      *logrus.Logger
}

// NewAccountService constructs an AccountService.
func NewAccountService(db *sql.DB, accounts *repository.AccountRepository, txRepo *repository.TransactionRepository, log *logrus.Logger) *AccountService {
	return &AccountService{db: db, accounts: accounts, txRepo: txRepo, log: log}
}

// Create opens a new account for the user.
func (s *AccountService) Create(userID int64) (*models.Account, error) {
	acc, err := s.accounts.Create(s.db, userID)
	if err != nil {
		s.log.WithError(err).Error("create account failed")
		return nil, apperr.Internal("failed to create account")
	}
	return acc, nil
}

// List returns all of the user's accounts.
func (s *AccountService) List(userID int64) ([]models.Account, error) {
	accounts, err := s.accounts.ListByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to list accounts")
	}
	return accounts, nil
}

// GetOwned fetches an account and verifies the caller owns it.
func (s *AccountService) GetOwned(userID, accountID int64) (*models.Account, error) {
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
	return acc, nil
}

// Deposit adds funds to the user's own account.
func (s *AccountService) Deposit(userID, accountID int64, amount float64) (*models.Account, error) {
	return s.mutate(userID, accountID, amount, models.TxDeposit, "deposit", true)
}

// Withdraw removes funds from the user's own account.
func (s *AccountService) Withdraw(userID, accountID int64, amount float64) (*models.Account, error) {
	return s.mutate(userID, accountID, amount, models.TxWithdraw, "withdrawal", false)
}

// mutate applies a credit (add) or debit (subtract) atomically with ownership
// and funds checks, recording a transaction.
func (s *AccountService) mutate(userID, accountID int64, amount float64, txType, desc string, add bool) (*models.Account, error) {
	if amount <= 0 {
		return nil, apperr.BadRequest("amount must be positive")
	}

	var result *models.Account
	err := repository.RunInTx(s.db, func(tx *sql.Tx) error {
		acc, err := s.accounts.GetByIDForUpdate(tx, accountID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound("account not found")
			}
			return apperr.Internal("failed to load account")
		}
		if acc.UserID != userID {
			return apperr.Forbidden("you do not own this account")
		}

		newBalance := acc.Balance + amount
		if !add {
			if acc.Balance < amount {
				return apperr.BadRequest("insufficient funds")
			}
			newBalance = acc.Balance - amount
		}

		if err := s.accounts.UpdateBalance(tx, acc.ID, newBalance); err != nil {
			return apperr.Internal("failed to update balance")
		}
		if _, err := s.txRepo.Create(tx, &models.Transaction{
			AccountID:   acc.ID,
			Amount:      amount,
			Type:        txType,
			Description: desc,
		}); err != nil {
			return apperr.Internal("failed to record transaction")
		}

		acc.Balance = newBalance
		result = acc
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

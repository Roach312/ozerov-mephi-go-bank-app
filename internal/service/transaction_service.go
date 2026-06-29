package service

import (
	"database/sql"
	"errors"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
)

// TransactionService handles transfers and transaction history.
type TransactionService struct {
	db       *sql.DB
	accounts *repository.AccountRepository
	txRepo   *repository.TransactionRepository
	log      *logrus.Logger
}

// NewTransactionService constructs a TransactionService.
func NewTransactionService(db *sql.DB, accounts *repository.AccountRepository, txRepo *repository.TransactionRepository, log *logrus.Logger) *TransactionService {
	return &TransactionService{db: db, accounts: accounts, txRepo: txRepo, log: log}
}

// Transfer moves funds from the user's account to another account atomically.
func (s *TransactionService) Transfer(userID int64, req models.TransferRequest) error {
	if err := req.Validate(); err != nil {
		return apperr.BadRequest(err.Error())
	}

	return repository.RunInTx(s.db, func(tx *sql.Tx) error {
		// Lock both rows in a deterministic order to avoid deadlocks.
		lowID, highID := req.FromAccountID, req.ToAccountID
		if lowID > highID {
			lowID, highID = highID, lowID
		}
		accLow, err := s.accounts.GetByIDForUpdate(tx, lowID)
		if err != nil {
			return mapAccountErr(err)
		}
		accHigh, err := s.accounts.GetByIDForUpdate(tx, highID)
		if err != nil {
			return mapAccountErr(err)
		}

		src, dst := accLow, accHigh
		if req.FromAccountID == highID {
			src, dst = accHigh, accLow
		}

		if src.UserID != userID {
			return apperr.Forbidden("you do not own the source account")
		}
		if src.Balance < req.Amount {
			return apperr.BadRequest("insufficient funds")
		}

		if err := s.accounts.UpdateBalance(tx, src.ID, src.Balance-req.Amount); err != nil {
			return apperr.Internal("failed to debit source account")
		}
		if err := s.accounts.UpdateBalance(tx, dst.ID, dst.Balance+req.Amount); err != nil {
			return apperr.Internal("failed to credit destination account")
		}

		dstID, srcID := dst.ID, src.ID
		if _, err := s.txRepo.Create(tx, &models.Transaction{
			AccountID:   src.ID,
			ToAccountID: &dstID,
			Amount:      req.Amount,
			Type:        models.TxTransferOut,
			Description: "transfer out",
		}); err != nil {
			return apperr.Internal("failed to record transaction")
		}
		if _, err := s.txRepo.Create(tx, &models.Transaction{
			AccountID:   dst.ID,
			ToAccountID: &srcID,
			Amount:      req.Amount,
			Type:        models.TxTransferIn,
			Description: "transfer in",
		}); err != nil {
			return apperr.Internal("failed to record transaction")
		}

		s.log.WithFields(logrus.Fields{
			"from": src.ID, "to": dst.ID, "amount": req.Amount,
		}).Info("transfer completed")
		return nil
	})
}

// History returns the user's most recent transactions.
func (s *TransactionService) History(userID int64) ([]models.Transaction, error) {
	txs, err := s.txRepo.ListByUser(s.db, userID, 100)
	if err != nil {
		return nil, apperr.Internal("failed to load transactions")
	}
	return txs, nil
}

func mapAccountErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound("account not found")
	}
	return apperr.Internal("failed to load account")
}

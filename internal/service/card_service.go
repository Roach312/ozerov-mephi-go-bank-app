package service

import (
	"database/sql"
	"errors"

	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/repository"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/security"
)

// CardService handles virtual card issuance, viewing, and payments.
type CardService struct {
	db         *sql.DB
	cards      *repository.CardRepository
	accounts   *repository.AccountRepository
	txRepo     *repository.TransactionRepository
	pgp        *security.PGPManager
	hmacSecret []byte
	log        *logrus.Logger
}

// NewCardService constructs a CardService.
func NewCardService(db *sql.DB, cards *repository.CardRepository, accounts *repository.AccountRepository, txRepo *repository.TransactionRepository, pgp *security.PGPManager, hmacSecret string, log *logrus.Logger) *CardService {
	return &CardService{
		db:         db,
		cards:      cards,
		accounts:   accounts,
		txRepo:     txRepo,
		pgp:        pgp,
		hmacSecret: []byte(hmacSecret),
		log:        log,
	}
}

// Issue generates a Luhn-valid card for the user's account, encrypting the
// number and expiry with PGP and hashing the CVV with bcrypt.
func (s *CardService) Issue(userID, accountID int64) (*models.Card, error) {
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

	number, err := security.GenerateCardNumber()
	if err != nil {
		return nil, apperr.Internal("failed to generate card number")
	}
	expiry := security.GenerateExpiry(3)
	cvv, err := security.GenerateCVV()
	if err != nil {
		return nil, apperr.Internal("failed to generate cvv")
	}

	numberEnc, err := s.pgp.Encrypt(number)
	if err != nil {
		return nil, apperr.Internal("failed to encrypt card number")
	}
	expiryEnc, err := s.pgp.Encrypt(expiry)
	if err != nil {
		return nil, apperr.Internal("failed to encrypt expiry")
	}
	cvvHash, err := security.HashCVV(cvv)
	if err != nil {
		return nil, apperr.Internal("failed to hash cvv")
	}

	rec := &models.CardRecord{
		AccountID:  accountID,
		NumberEnc:  numberEnc,
		ExpiryEnc:  expiryEnc,
		CVVHash:    cvvHash,
		NumberHMAC: security.ComputeHMAC(number, s.hmacSecret),
	}
	created, err := s.cards.Create(s.db, rec)
	if err != nil {
		s.log.WithError(err).Error("create card failed")
		return nil, apperr.Internal("failed to issue card")
	}

	s.log.WithField("card_id", created.ID).Info("card issued")
	return &models.Card{
		ID:        created.ID,
		AccountID: created.AccountID,
		Number:    number,
		Expiry:    expiry,
		CVV:       cvv,
		CreatedAt: created.CreatedAt,
	}, nil
}

// List returns the user's cards with the number and expiry decrypted.
func (s *CardService) List(userID int64) ([]models.Card, error) {
	recs, err := s.cards.ListByUser(s.db, userID)
	if err != nil {
		return nil, apperr.Internal("failed to list cards")
	}

	cards := make([]models.Card, 0, len(recs))
	for _, rec := range recs {
		number, err := s.pgp.Decrypt(rec.NumberEnc)
		if err != nil {
			s.log.WithError(err).WithField("card_id", rec.ID).Error("decrypt card number failed")
			return nil, apperr.Internal("failed to decrypt card data")
		}
		if !security.ValidHMAC(number, rec.NumberHMAC, s.hmacSecret) {
			s.log.WithField("card_id", rec.ID).Warn("card number HMAC mismatch - possible tampering")
			return nil, apperr.Internal("card integrity check failed")
		}
		expiry, err := s.pgp.Decrypt(rec.ExpiryEnc)
		if err != nil {
			return nil, apperr.Internal("failed to decrypt card data")
		}
		cards = append(cards, models.Card{
			ID:        rec.ID,
			AccountID: rec.AccountID,
			Number:    number,
			Expiry:    expiry,
			CreatedAt: rec.CreatedAt,
		})
	}
	return cards, nil
}

// Pay charges the card's account after verifying ownership and CVV.
func (s *CardService) Pay(userID, cardID int64, req models.CardPaymentRequest) error {
	if err := req.Validate(); err != nil {
		return apperr.BadRequest(err.Error())
	}

	rec, err := s.cards.GetByID(s.db, cardID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound("card not found")
		}
		return apperr.Internal("failed to load card")
	}

	acc, err := s.accounts.GetByID(s.db, rec.AccountID)
	if err != nil {
		return apperr.Internal("failed to load account")
	}
	if acc.UserID != userID {
		return apperr.Forbidden("you do not own this card")
	}
	if !security.CheckCVV(rec.CVVHash, req.CVV) {
		return apperr.Forbidden("invalid cvv")
	}

	desc := req.Description
	if desc == "" {
		desc = "card payment"
	}

	return repository.RunInTx(s.db, func(tx *sql.Tx) error {
		locked, err := s.accounts.GetByIDForUpdate(tx, rec.AccountID)
		if err != nil {
			return apperr.Internal("failed to load account")
		}
		if locked.Balance < req.Amount {
			return apperr.BadRequest("insufficient funds")
		}
		if err := s.accounts.UpdateBalance(tx, locked.ID, locked.Balance-req.Amount); err != nil {
			return apperr.Internal("failed to update balance")
		}
		if _, err := s.txRepo.Create(tx, &models.Transaction{
			AccountID:   locked.ID,
			Amount:      req.Amount,
			Type:        models.TxCardPayment,
			Description: desc,
		}); err != nil {
			return apperr.Internal("failed to record transaction")
		}
		return nil
	})
}

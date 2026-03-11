package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
	appdb "github.com/maneeshsagar/transfer/db"
	"github.com/maneeshsagar/transfer/domain"
	"github.com/maneeshsagar/transfer/repository"
)

var (
	ErrInvalidWalletID     = errors.New("invalid wallet id")
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrNegativeBalance     = errors.New("initial balance cannot be negative")
	ErrSameWalletTransfer  = errors.New("from and to wallets must be different")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrIdempotencyConflict = errors.New("idempotency key reuse with different transfer details")
)

type TransferService interface {
	Transfer(ctx context.Context, fromWalletID, toWalletID string, amount int64, idempotencyKey string) (*domain.Transfer, error)
	AddWallet(ctx context.Context, ownerID string, initialBalance int64) (string, error)
	GetWalletBalance(ctx context.Context, walletID string) (int64, error)
}

type transferService struct {
	walletRepo   repository.WalletRepository
	transferRepo repository.TransferRepository
	ledgerRepo   repository.LedgerRepository
	txm          appdb.TxManager
}

func NewTransferService(
	walletRepo repository.WalletRepository,
	transferRepo repository.TransferRepository,
	ledgerRepo repository.LedgerRepository,
	txm appdb.TxManager,
) TransferService {
	return &transferService{
		walletRepo:   walletRepo,
		transferRepo: transferRepo,
		ledgerRepo:   ledgerRepo,
		txm:          txm,
	}
}

func (s *transferService) Transfer(ctx context.Context, fromWalletID, toWalletID string, amount int64, idempotencyKey string) (*domain.Transfer, error) {
	fromID, toID, err := validateTransferRequest(fromWalletID, toWalletID, amount, idempotencyKey)
	if err != nil {
		return nil, err
	}

	result, businessError, transactionError := s.executeTransferTransaction(ctx, fromID, toID, amount, idempotencyKey)
	if transactionError != nil {
		return mapTransactionError(result, transactionError)
	}
	if businessError != nil {
		return mapBusinessError(result, businessError)
	}
	return result, nil
}

func validateTransferRequest(fromWalletID, toWalletID string, amount int64, idempotencyKey string) (uuid.UUID, uuid.UUID, error) {
	if amount <= 0 {
		return uuid.Nil, uuid.Nil, ErrInvalidAmount
	}
	if idempotencyKey == "" {
		return uuid.Nil, uuid.Nil, errors.New("idempotency key is required")
	}

	fromID, err := uuid.Parse(fromWalletID)
	if err != nil {
		return uuid.Nil, uuid.Nil, ErrInvalidWalletID
	}
	toID, err := uuid.Parse(toWalletID)
	if err != nil {
		return uuid.Nil, uuid.Nil, ErrInvalidWalletID
	}
	if fromID == toID {
		return uuid.Nil, uuid.Nil, ErrSameWalletTransfer
	}
	return fromID, toID, nil
}

func (s *transferService) executeTransferTransaction(
	ctx context.Context,
	fromID, toID uuid.UUID,
	amount int64,
	idempotencyKey string,
) (*domain.Transfer, error, error) {
	var result *domain.Transfer
	var businessErr error

	txErr := s.txm.Execute(ctx, func(txCtx context.Context) error {
		transfer, err := s.resolveOrCreateTransfer(txCtx, fromID, toID, amount, idempotencyKey)
		if err != nil {
			return err
		}

		if isTerminalTransfer(transfer) {
			result = transfer
			return nil
		}

		businessErr, err = s.processPendingTransfer(txCtx, transfer, fromID, toID, amount)
		if err != nil {
			return err
		}
		result = transfer
		return nil
	})

	return result, businessErr, txErr
}

func (s *transferService) processPendingTransfer(
	ctx context.Context,
	transfer *domain.Transfer,
	fromID, toID uuid.UUID,
	amount int64,
) (error, error) {
	wallets, err := s.walletRepo.GetWalletsForUpdate(ctx, []uuid.UUID{fromID, toID})
	if err != nil {
		return nil, err
	}
	if len(wallets) != 2 {
		return nil, repository.ErrWalletNotFound
	}

	from := wallets[fromID]
	if from.Balance < amount {
		if err := s.markTransferFailed(ctx, transfer, "insufficient funds"); err != nil {
			return nil, err
		}
		return repository.ErrInsufficientFunds, nil
	}

	if err := s.applyTransfer(ctx, transfer, fromID, toID, amount); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *transferService) markTransferFailed(ctx context.Context, transfer *domain.Transfer, reason string) error {
	if err := s.transferRepo.UpdateStatus(ctx, transfer.ID, constants.StatusFailed, &reason); err != nil {
		return err
	}
	transfer.Status = constants.StatusFailed
	transfer.FailureReason = &reason
	return nil
}

func (s *transferService) applyTransfer(
	ctx context.Context,
	transfer *domain.Transfer,
	fromID, toID uuid.UUID,
	amount int64,
) error {
	if err := s.walletRepo.DebitWallet(ctx, fromID, amount); err != nil {
		return err
	}
	if err := s.walletRepo.CreditWallet(ctx, toID, amount); err != nil {
		return err
	}
	if err := s.ledgerRepo.CreateTransferEntries(ctx, transfer.ID, fromID, toID, amount); err != nil {
		return err
	}
	if err := s.transferRepo.UpdateStatus(ctx, transfer.ID, constants.StatusProcessed, nil); err != nil {
		return err
	}
	transfer.Status = constants.StatusProcessed
	return nil
}

func isTerminalTransfer(transfer *domain.Transfer) bool {
	return transfer.Status == constants.StatusProcessed || transfer.Status == constants.StatusFailed
}

func mapTransactionError(result *domain.Transfer, txErr error) (*domain.Transfer, error) {
	switch {
	case errors.Is(txErr, repository.ErrWalletNotFound):
		return result, ErrWalletNotFound
	case errors.Is(txErr, repository.ErrIdempotencyConflict):
		return result, ErrIdempotencyConflict
	default:
		return result, txErr
	}
}

func mapBusinessError(result *domain.Transfer, businessErr error) (*domain.Transfer, error) {
	if errors.Is(businessErr, repository.ErrInsufficientFunds) {
		return result, ErrInsufficientFunds
	}
	return result, businessErr
}

// resolveOrCreateTransfer handles the idempotency check + insert race.
func (s *transferService) resolveOrCreateTransfer(
	ctx context.Context, fromID, toID uuid.UUID, amount int64, key string,
) (*domain.Transfer, error) {
	existing, err := s.transferRepo.GetByIdempotencyKeyForUpdate(ctx, key)
	if err == nil {
		if existing.FromWalletID != fromID || existing.ToWalletID != toID || existing.Amount != amount {
			return nil, repository.ErrIdempotencyConflict
		}
		return existing, nil
	}
	if !errors.Is(err, repository.ErrTransferNotFound) {
		return nil, err
	}

	transfer := &domain.Transfer{
		ID:             uuid.New(),
		IdempotencyKey: key,
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         amount,
		Status:         constants.StatusPending,
	}
	if err := s.transferRepo.CreateTransfer(ctx, transfer); err != nil {
		if !errors.Is(err, repository.ErrDuplicateKey) {
			return nil, err
		}
		// Lost the insert race. Fetch the winner's record and validate.
		existing, getErr := s.transferRepo.GetByIdempotencyKeyForUpdate(ctx, key)
		if getErr != nil {
			return nil, getErr
		}
		if existing.FromWalletID != fromID || existing.ToWalletID != toID || existing.Amount != amount {
			return nil, repository.ErrIdempotencyConflict
		}
		return existing, nil
	}
	return transfer, nil
}

func (s *transferService) AddWallet(ctx context.Context, ownerID string, initialBalance int64) (string, error) {
	if initialBalance < 0 {
		return "", ErrNegativeBalance
	}
	return s.walletRepo.CreateWallet(ctx, ownerID, initialBalance)
}

func (s *transferService) GetWalletBalance(ctx context.Context, walletID string) (int64, error) {
	id, err := uuid.Parse(walletID)
	if err != nil {
		return 0, ErrInvalidWalletID
	}

	balance, err := s.walletRepo.GetWalletBalanceByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrWalletNotFound) {
			return 0, ErrWalletNotFound
		}
		return 0, err
	}
	return balance, nil
}

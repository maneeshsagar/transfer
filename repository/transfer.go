package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
	appdb "github.com/maneeshsagar/transfer/db"
	"github.com/maneeshsagar/transfer/domain"
	"github.com/maneeshsagar/transfer/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrTransferNotFound    = errors.New("transfer not found")
	ErrDuplicateKey        = errors.New("duplicate idempotency key")
	ErrIdempotencyConflict = errors.New("idempotency key reuse with different transfer details")
	ErrInsufficientFunds   = errors.New("insufficient funds")
)

type TransferRepository interface {
	CreateTransfer(ctx context.Context, t *domain.Transfer) error
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transfer, error)
	GetByIdempotencyKeyForUpdate(ctx context.Context, key string) (*domain.Transfer, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status constants.TransferStatus, reason *string) error
}

type transferRepository struct {
	db *gorm.DB
}

func NewTransferRepository(db *gorm.DB) TransferRepository {
	return &transferRepository{db: db}
}

func (r *transferRepository) CreateTransfer(ctx context.Context, t *domain.Transfer) error {
	row := domainToTransferModel(t)
	if err := appdb.GetDB(ctx, r.db).Create(&row).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateKey
		}
		return err
	}
	t.ID = row.ID
	return nil
}

func (r *transferRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transfer, error) {
	return r.getByKey(appdb.GetDB(ctx, r.db), key, false)
}

func (r *transferRepository) GetByIdempotencyKeyForUpdate(ctx context.Context, key string) (*domain.Transfer, error) {
	return r.getByKey(appdb.GetDB(ctx, r.db), key, true)
}

func (r *transferRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status constants.TransferStatus, reason *string) error {
	return appdb.GetDB(ctx, r.db).
		Model(&models.Transfer{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "failure_reason": reason}).Error
}

func (r *transferRepository) getByKey(db *gorm.DB, key string, forUpdate bool) (*domain.Transfer, error) {
	query := db.Model(&models.Transfer{})
	if forUpdate {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	var t models.Transfer
	if err := query.First(&t, "idempotency_key = ?", key).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTransferNotFound
		}
		return nil, err
	}
	return transferModelToDomain(&t), nil
}

func isUniqueViolation(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}

func transferModelToDomain(m *models.Transfer) *domain.Transfer {
	return &domain.Transfer{
		ID:             m.ID,
		IdempotencyKey: m.IdempotencyKey,
		FromWalletID:   m.FromWalletID,
		ToWalletID:     m.ToWalletID,
		Amount:         m.Amount,
		Status:         m.Status,
		FailureReason:  m.FailureReason,
	}
}

func domainToTransferModel(d *domain.Transfer) models.Transfer {
	return models.Transfer{
		ID:             d.ID,
		IdempotencyKey: d.IdempotencyKey,
		FromWalletID:   d.FromWalletID,
		ToWalletID:     d.ToWalletID,
		Amount:         d.Amount,
		Status:         d.Status,
		FailureReason:  d.FailureReason,
	}
}

package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
	appdb "github.com/maneeshsagar/transfer/db"
	"github.com/maneeshsagar/transfer/models"
	"gorm.io/gorm"
)

type LedgerRepository interface {
	CreateTransferEntries(ctx context.Context, transferID, fromWalletID, toWalletID uuid.UUID, amount int64) error
	GetEntriesByWalletID(ctx context.Context, walletID uuid.UUID) ([]models.Ledger, error)
}

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepository{db: db}
}

func (r *ledgerRepository) CreateTransferEntries(ctx context.Context, transferID, fromWalletID, toWalletID uuid.UUID, amount int64) error {
	entries := []models.Ledger{
		{TransferID: transferID, WalletID: fromWalletID, Amount: amount, EntryType: constants.EntryDebit},
		{TransferID: transferID, WalletID: toWalletID, Amount: amount, EntryType: constants.EntryCredit},
	}
	return appdb.GetDB(ctx, r.db).Create(&entries).Error
}

func (r *ledgerRepository) GetEntriesByWalletID(ctx context.Context, walletID uuid.UUID) ([]models.Ledger, error) {
	var entries []models.Ledger
	if err := appdb.GetDB(ctx, r.db).Where("wallet_id = ?", walletID).Order("id ASC").Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}

package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	appdb "github.com/maneeshsagar/transfer/db"
	"github.com/maneeshsagar/transfer/domain"
	"github.com/maneeshsagar/transfer/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrWalletNotFound = errors.New("wallet not found")

type WalletRepository interface {
	CreateWallet(ctx context.Context, ownerID string, initialBalance int64) (string, error)
	GetWalletByID(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
	GetWalletBalanceByID(ctx context.Context, walletID uuid.UUID) (int64, error)
	GetWalletsForUpdate(ctx context.Context, walletIDs []uuid.UUID) (map[uuid.UUID]*domain.Wallet, error)
	DebitWallet(ctx context.Context, walletID uuid.UUID, amount int64) error
	CreditWallet(ctx context.Context, walletID uuid.UUID, amount int64) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) CreateWallet(ctx context.Context, ownerID string, initialBalance int64) (string, error) {
	wallet := models.Wallet{
		ID:      uuid.New(),
		Owner:   ownerID,
		Balance: initialBalance,
	}
	if err := appdb.GetDB(ctx, r.db).Create(&wallet).Error; err != nil {
		return "", err
	}
	return wallet.ID.String(), nil
}

func (r *walletRepository) GetWalletByID(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	var wallet models.Wallet
	if err := appdb.GetDB(ctx, r.db).First(&wallet, "id = ?", walletID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}
	return walletModelToDomain(&wallet), nil
}

func (r *walletRepository) GetWalletBalanceByID(ctx context.Context, walletID uuid.UUID) (int64, error) {
	wallet, err := r.GetWalletByID(ctx, walletID)
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}

// GetWalletsForUpdate locks the given wallets with SELECT ... FOR UPDATE
// and returns them keyed by ID. Must be called within a transaction.
func (r *walletRepository) GetWalletsForUpdate(ctx context.Context, walletIDs []uuid.UUID) (map[uuid.UUID]*domain.Wallet, error) {
	var wallets []models.Wallet
	err := appdb.GetDB(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN ?", walletIDs).
		Order("id ASC").
		Find(&wallets).Error
	if err != nil {
		return nil, err
	}

	out := make(map[uuid.UUID]*domain.Wallet, len(wallets))
	for i := range wallets {
		out[wallets[i].ID] = walletModelToDomain(&wallets[i])
	}
	return out, nil
}

func (r *walletRepository) DebitWallet(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return appdb.GetDB(ctx, r.db).
		Model(&models.Wallet{}).
		Where("id = ?", walletID).
		Update("balance", gorm.Expr("balance - ?", amount)).Error
}

func (r *walletRepository) CreditWallet(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return appdb.GetDB(ctx, r.db).
		Model(&models.Wallet{}).
		Where("id = ?", walletID).
		Update("balance", gorm.Expr("balance + ?", amount)).Error
}

func walletModelToDomain(m *models.Wallet) *domain.Wallet {
	return &domain.Wallet{
		ID:      m.ID,
		Owner:   m.Owner,
		Balance: m.Balance,
	}
}

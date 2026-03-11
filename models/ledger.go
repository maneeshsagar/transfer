package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
)

type Ledger struct {
	ID         int64               `gorm:"primaryKey;autoIncrement"`
	TransferID uuid.UUID           `gorm:"type:uuid;not null;index"`
	WalletID   uuid.UUID           `gorm:"type:uuid;not null;index"`
	Amount     int64               `gorm:"not null"`
	EntryType  constants.EntryType `gorm:"type:varchar(20);not null"`
	CreatedAt  time.Time
}

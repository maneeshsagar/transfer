package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
)

type Transfer struct {
	ID             uuid.UUID                `gorm:"type:uuid;primaryKey"`
	IdempotencyKey string                   `gorm:"not null;uniqueIndex"`
	FromWalletID   uuid.UUID                `gorm:"type:uuid;not null;index"`
	ToWalletID     uuid.UUID                `gorm:"type:uuid;not null;index"`
	Amount         int64                    `gorm:"not null;check:amount_positive,amount > 0"`
	Status         constants.TransferStatus `gorm:"type:varchar(20);not null;index"`
	FailureReason  *string                  `gorm:"type:text"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

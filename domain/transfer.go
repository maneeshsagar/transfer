package domain

import (
	"github.com/google/uuid"
	"github.com/maneeshsagar/transfer/constants"
)

type Transfer struct {
	ID             uuid.UUID
	IdempotencyKey string
	FromWalletID   uuid.UUID
	ToWalletID     uuid.UUID
	Amount         int64
	Status         constants.TransferStatus
	FailureReason  *string
}

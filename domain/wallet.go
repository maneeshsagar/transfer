package domain

import "github.com/google/uuid"

type Wallet struct {
	ID      uuid.UUID
	Owner   string
	Balance int64
}

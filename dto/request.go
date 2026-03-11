package dto

type CreateWalletRequest struct {
	Owner   string `json:"owner" binding:"required"`
	Balance int64  `json:"balance" binding:"required"`
}

type CreateTransferRequest struct {
	IdempotencyKey string `json:"idempotency_key" binding:"required"`
	FromWalletID   string `json:"from_wallet_id" binding:"required"`
	ToWalletID     string `json:"to_wallet_id" binding:"required"`
	Amount         int64  `json:"amount" binding:"required,gt=0"`
}

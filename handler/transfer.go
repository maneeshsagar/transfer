package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/maneeshsagar/transfer/dto"
	"github.com/maneeshsagar/transfer/domain"
	"github.com/maneeshsagar/transfer/service"
)

func transferToResponse(t *domain.Transfer) dto.TransferResponse {
	return dto.TransferResponse{
		ID:             t.ID.String(),
		IdempotencyKey: t.IdempotencyKey,
		FromWalletID:   t.FromWalletID.String(),
		ToWalletID:     t.ToWalletID.String(),
		Amount:         t.Amount,
		Status:         string(t.Status),
	}
}

func (h *Handler) Transfer(c *gin.Context) {
	var req dto.CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	txn, err := h.service.Transfer(ctx, req.FromWalletID, req.ToWalletID, req.Amount, req.IdempotencyKey)
	if err != nil {
		writeTransferError(c, err, txn)
		return
	}

	c.JSON(http.StatusCreated, transferToResponse(txn))
}

func writeTransferError(c *gin.Context, err error, txn *domain.Transfer) {
	switch {
	case errors.Is(err, service.ErrInvalidWalletID),
		errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, service.ErrSameWalletTransfer):
		writeError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrWalletNotFound):
		writeError(c, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInsufficientFunds):
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":    err.Error(),
			"transfer": transferToResponse(txn),
		})
	case errors.Is(err, service.ErrIdempotencyConflict):
		writeError(c, http.StatusConflict, err.Error())
	default:
		writeInternalError(c)
	}
}

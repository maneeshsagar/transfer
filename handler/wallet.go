package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/maneeshsagar/transfer/dto"
	"github.com/maneeshsagar/transfer/service"
)

func (h *Handler) CreateWallet(c *gin.Context) {
	var req dto.CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	wallet, err := h.service.AddWallet(ctx, req.Owner, req.Balance)
	if err != nil {
		writeCreateWalletError(c, err)
		return
	}

	writeMessage(c, http.StatusCreated, "wallet_id", wallet)
}

func (h *Handler) GetWallet(c *gin.Context) {
	ctx := c.Request.Context()
	walletID := c.Param("id")

	balance, err := h.service.GetWalletBalance(ctx, walletID)
	if err != nil {
		writeGetWalletError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"wallet_id": walletID, "balance": balance})
}

func writeCreateWalletError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrNegativeBalance) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	writeError(c, http.StatusInternalServerError, "failed to create wallet")
}

func writeGetWalletError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidWalletID):
		writeError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrWalletNotFound):
		writeError(c, http.StatusNotFound, err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "failed to retrieve wallet balance")
	}
}

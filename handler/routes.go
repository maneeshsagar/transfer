package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/maneeshsagar/transfer/dto"
	"github.com/maneeshsagar/transfer/service"
)

type Handler struct {
	service service.TransferService
}

func NewHandler(service service.TransferService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "healthy"})
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.HealthCheck)
	router.POST("/wallet", h.CreateWallet)
	router.GET("/wallet/:id", h.GetWallet)

	router.POST("/transfers", h.Transfer)
}

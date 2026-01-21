package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"venturo-go-skeleton/features/cashier/dto"
	"venturo-go-skeleton/features/cashier/service"
)

type Handler struct {
	svc service.CashierService
}

func NewHandler(svc service.CashierService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Pay(c *gin.Context) {
	var req dto.PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.svc.Pay(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

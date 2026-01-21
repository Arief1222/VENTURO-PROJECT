package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"venturo-go-skeleton/features/stock_adjustment/service"
)

type OptionsHandler struct {
	svc service.OptionsService
}

func NewOptionsHandler(svc service.OptionsService) *OptionsHandler {
	return &OptionsHandler{svc: svc}
}

// GET /core/v1/stock-adjustments/options/items?search=abc
func (h *OptionsHandler) ItemOptions(c *gin.Context) {
	search := c.Query("search")
	rows, err := h.svc.ItemOptions(c.Request.Context(), search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// GET /core/v1/stock-adjustments/options/warehouses
func (h *OptionsHandler) WarehouseOptions(c *gin.Context) {
	rows, err := h.svc.WarehouseOptions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

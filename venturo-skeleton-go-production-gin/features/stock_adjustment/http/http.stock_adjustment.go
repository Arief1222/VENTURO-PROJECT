package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"venturo-go-skeleton/features/stock_adjustment/service"
)

type StockAdjustmentHandler struct {
	svc service.StockAdjustmentService
}

func NewStockAdjustmentHandler(svc service.StockAdjustmentService) *StockAdjustmentHandler {
	return &StockAdjustmentHandler{svc: svc}
}

// ambil user_id dari context (uuid.UUID atau string)
func getUserIDString(c *gin.Context) (string, bool) {
	v, ok := c.Get("user_id")
	if !ok {
		return "", false
	}

	switch t := v.(type) {
	case uuid.UUID:
		return t.String(), true
	case string:
		if t == "" {
			return "", false
		}
		return t, true
	default:
		return "", false
	}
}

// ambil param UUID dari path, contoh: /stock-adjustments/:id
func getUUIDParam(c *gin.Context, name string) (string, bool, string) {
	raw := strings.TrimSpace(c.Param(name))
	if raw == "" {
		return "", false, raw
	}
	if _, err := uuid.Parse(raw); err != nil {
		return "", false, raw
	}
	return raw, true, raw
}

func (h *StockAdjustmentHandler) CreateDraft(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	var req service.CreateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	doc, err := h.svc.CreateDraft(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": doc})
}

func (h *StockAdjustmentHandler) UpdateDraft(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	id, okID, raw := getUUIDParam(c, "id")
	if !okID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "raw": raw})
		return
	}

	var req service.UpdateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	doc, err := h.svc.UpdateDraft(c.Request.Context(), userID, id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": doc})
}

func (h *StockAdjustmentHandler) Submit(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	id, okID, raw := getUUIDParam(c, "id")
	if !okID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "raw": raw})
		return
	}

	doc, err := h.svc.Submit(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": doc})
}

func (h *StockAdjustmentHandler) Approve(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	id, okID, raw := getUUIDParam(c, "id")
	if !okID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "raw": raw})
		return
	}

	doc, err := h.svc.Approve(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": doc})
}

func (h *StockAdjustmentHandler) Reject(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	id, okID, raw := getUUIDParam(c, "id")
	if !okID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "raw": raw})
		return
	}

	var req service.RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	doc, err := h.svc.Reject(c.Request.Context(), userID, id, req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": doc})
}

func (h *StockAdjustmentHandler) DeleteDraft(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	id, okID, raw := getUUIDParam(c, "id")
	if !okID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "raw": raw})
		return
	}

	if err := h.svc.DeleteDraft(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *StockAdjustmentHandler) ListMine(c *gin.Context) {
	userID, ok := getUserIDString(c)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	rows, err := h.svc.ListMine(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": rows})
}

func (h *StockAdjustmentHandler) ListSubmitted(c *gin.Context) {
	rows, err := h.svc.ListSubmitted(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": rows})
}

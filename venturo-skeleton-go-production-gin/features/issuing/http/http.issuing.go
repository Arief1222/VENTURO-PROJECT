package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"venturo-go-skeleton/features/issuing/service"
)

type IssuingHandler struct {
	svc service.IssuingService
}

func NewIssuingHandler(s service.IssuingService) *IssuingHandler {
	return &IssuingHandler{svc: s}
}

func (h *IssuingHandler) RegisterRoutes(r *gin.RouterGroup) {
	grp := r.Group("/issuings")
	grp.POST("", h.CreateDraft)
	grp.GET("", h.GetAll)
	grp.GET("/:id", h.GetByID)
	grp.PUT("/:id", h.UpdateDraft)
	grp.DELETE("/:id", h.DeleteDraft)

	grp.POST("/:id/post", h.Post)
}

func (h *IssuingHandler) CreateDraft(c *gin.Context) {
	var req service.CreateIssuingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ LANGSUNG ISI (sementara, samain receiving)
	createdBy := "1d84d80c-83ec-4aa6-8aea-54d7d0644397"

	trx, err := h.svc.CreateDraft(req, createdBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, trx)
}

func (h *IssuingHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *IssuingHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	data, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Issuing not found"})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *IssuingHandler) UpdateDraft(c *gin.Context) {
	id := c.Param("id")

	var req service.CreateIssuingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.UpdateDraft(id, req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Issuing updated"})
}

func (h *IssuingHandler) DeleteDraft(c *gin.Context) {
	id := c.Param("id")

	if err := h.svc.DeleteDraft(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Issuing deleted"})
}

func (h *IssuingHandler) Post(c *gin.Context) {
	id := c.Param("id")

	// ✅ LANGSUNG ISI (sementara, samain receiving)
	approvedBy := "1d84d80c-83ec-4aa6-8aea-54d7d0644397"

	if err := h.svc.Post(id, approvedBy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Issuing posted"})
}

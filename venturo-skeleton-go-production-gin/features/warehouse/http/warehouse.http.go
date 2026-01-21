package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"venturo-go-skeleton/features/warehouse/model"
	"venturo-go-skeleton/features/warehouse/service"
)

type WarehouseHandler struct {
	svc service.WarehouseService
}

func NewWarehouseHandler(s service.WarehouseService) *WarehouseHandler {
	return &WarehouseHandler{svc: s}
}

// DTO request
type WarehouseRequest struct {
	Name           string  `json:"name" binding:"required"`
	Address        string  `json:"address"`
	ChiefID        *string `json:"chief_id"`          // id user (string uuid)
	GoogleMapsLink string  `json:"google_maps_link"`  // link maps
}

// RegisterRoutes dipanggil dari SetupRoutes(apiv1)
func (h *WarehouseHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/warehouses", h.Create)          // POST   /core/v1/warehouses
	r.GET("/warehouses", h.GetAll)           // GET    /core/v1/warehouses
	r.GET("/warehouses/:id", h.GetByID)      // GET    /core/v1/warehouses/:id
	r.PUT("/warehouses/:id", h.Update)       // PUT    /core/v1/warehouses/:id
	r.DELETE("/warehouses/:id", h.Delete)    // DELETE /core/v1/warehouses/:id
}

func (h *WarehouseHandler) Create(c *gin.Context) {
	var req WarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var chiefUUID *uuid.UUID
	if req.ChiefID != nil && *req.ChiefID != "" {
		id, err := uuid.Parse(*req.ChiefID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chief_id"})
			return
		}
		chiefUUID = &id
	}

	w := model.Warehouse{
		Name:           req.Name,
		Address:        req.Address,
		ChiefID:        chiefUUID,
		GoogleMapsLink: req.GoogleMapsLink,
	}

	if err := h.svc.Create(&w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, w)
}

func (h *WarehouseHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *WarehouseHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	data, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Warehouse not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *WarehouseHandler) Update(c *gin.Context) {
	id := c.Param("id")

	existing, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Warehouse not found"})
		return
	}

	var req WarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var chiefUUID *uuid.UUID
	if req.ChiefID != nil && *req.ChiefID != "" {
		parsed, err := uuid.Parse(*req.ChiefID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chief_id"})
			return
		}
		chiefUUID = &parsed
	}

	existing.Name = req.Name
	existing.Address = req.Address
	existing.ChiefID = chiefUUID
	existing.GoogleMapsLink = req.GoogleMapsLink

	if err := h.svc.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Warehouse updated"})
}

func (h *WarehouseHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Warehouse deleted"})
}

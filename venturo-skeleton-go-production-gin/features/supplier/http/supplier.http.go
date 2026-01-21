package http

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "venturo-go-skeleton/features/supplier/model"
    "venturo-go-skeleton/features/supplier/service"
)

type SupplierHandler struct {
    svc service.SupplierService
}

func NewSupplierHandler(s service.SupplierService) *SupplierHandler {
    return &SupplierHandler{svc: s}
}

// r di sini nanti dikirim dari apiv1 (/core/v1)
// jadi path finalnya: /core/v1/suppliers, dll.
func (h *SupplierHandler) RegisterRoutes(r *gin.RouterGroup) {
    r.POST("/suppliers", h.Create)         // POST   /core/v1/suppliers
    r.GET("/suppliers", h.GetAll)          // GET    /core/v1/suppliers
    r.GET("/suppliers/:id", h.GetByID)     // GET    /core/v1/suppliers/:id
    r.PUT("/suppliers/:id", h.Update)      // PUT    /core/v1/suppliers/:id
    r.DELETE("/suppliers/:id", h.Delete)   // DELETE /core/v1/suppliers/:id
}

func (h *SupplierHandler) Create(c *gin.Context) {
    var req model.Supplier
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.svc.Create(&req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, req)
}

func (h *SupplierHandler) GetAll(c *gin.Context) {
    data, err := h.svc.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, data)
}

func (h *SupplierHandler) GetByID(c *gin.Context) {
    id := c.Param("id")

    data, err := h.svc.GetByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
        return
    }

    c.JSON(http.StatusOK, data)
}

func (h *SupplierHandler) Update(c *gin.Context) {
    id := c.Param("id")

    existing, err := h.svc.GetByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
        return
    }

    var req model.Supplier
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    req.ID = existing.ID

    if err := h.svc.Update(&req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Supplier updated"})
}

func (h *SupplierHandler) Delete(c *gin.Context) {
    id := c.Param("id")

    if err := h.svc.Delete(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Supplier deleted"})
}

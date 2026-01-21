package http

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"venturo-go-skeleton/features/item/model"
	"venturo-go-skeleton/features/item/service"
)

type ItemHandler struct {
	svc service.ItemService
}

func NewItemHandler(svc service.ItemService) *ItemHandler {
	return &ItemHandler{svc: svc}
}

func (h *ItemHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/items", h.CreateItem)
	r.GET("/items", h.GetItems)
	r.GET("/items/:id", h.GetItem)
	r.PUT("/items/:id", h.UpdateItem)
	r.DELETE("/items/:id", h.DeleteItem)
	r.POST("/items/:id/image", h.UploadItemImage)
	 r.POST("/items/:id/detail-file", h.UploadItemDetailFile)
}

// CREATE
func (h *ItemHandler) CreateItem(c *gin.Context) {
	var req struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := &model.Item{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	if err := h.svc.Create(item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusCreated, item)
}

// LIST
func (h *ItemHandler) GetItems(c *gin.Context) {
	items, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, items)
}

// DETAIL
func (h *ItemHandler) GetItem(c *gin.Context) {
	id := c.Param("id")
	item, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}
	c.IndentedJSON(http.StatusOK, item)
}

// UPDATE (partial-friendly)
func (h *ItemHandler) UpdateItem(c *gin.Context) {
	idStr := c.Param("id")

	uid, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	// ambil data lama
	existing, err := h.svc.GetByID(uid.String())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	// pakai pointer agar field opsional bisa di-skip
	var req struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		Price       *float64 `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}

	if err := h.svc.Update(&model.Item{
		ID:          existing.ID,
		Name:        existing.Name,
		Description: existing.Description,
		Price:       existing.Price,
		ImageURL:    existing.ImageURL,
		DetailFileURL: existing.DetailFileURL,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "item updated"})
}

// DELETE
func (h *ItemHandler) DeleteItem(c *gin.Context) {
	id := c.Param("id")

	// opsional: cek dulu agar bisa balikin 404 kalau tidak ada
	if _, err := h.svc.GetByID(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "item deleted"})
}

// UPLOAD IMAGE
func (h *ItemHandler) UploadItemImage(c *gin.Context) {
	id := c.Param("id")

	// pastikan item ada
	itm, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'image' (file) is required"})
		return
	}

	// batas ukuran 5MB
	const maxSize = 5 * 1024 * 1024
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image too large (max 5MB)"})
		return
	}

	// validasi ekstensi
	if !isAllowedImage(file) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only .jpg .jpeg .png .webp allowed"})
		return
	}

	// buat folder uploads/items
	dstDir := filepath.Join("uploads", "items")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create upload directory"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	dstPath := filepath.Join(dstDir, filename)

	if err := c.SaveUploadedFile(file, dstPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	publicURL := fmt.Sprintf("/uploads/items/%s", filename)

	// update kolom image_url
	itm.ImageURL = publicURL
	if err := h.svc.Update(&model.Item{
		ID:          itm.ID,
		Name:        itm.Name,
		Description: itm.Description,
		Price:       itm.Price,
		ImageURL:    itm.ImageURL,
	}); err != nil {
		_ = os.Remove(dstPath) // rollback file kalau DB gagal
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item with image url"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "image uploaded", "image_url": publicURL})
}
// UPLOAD DETAIL FILE (PDF)
func (h *ItemHandler) UploadItemDetailFile(c *gin.Context) {
    id := c.Param("id")

    // pastikan item ada
    itm, err := h.svc.GetByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
        return
    }

    // ambil file dari field "file" (boleh kamu ganti misal "detail_file")
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "field 'file' (pdf) is required"})
        return
    }

    // batas ukuran 10MB (silakan sesuaikan)
    const maxSize = 10 * 1024 * 1024
    if file.Size > maxSize {
        c.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 10MB)"})
        return
    }

    // validasi hanya PDF
    if !isAllowedPDF(file) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "only .pdf allowed"})
        return
    }

    // folder uploads/items/details
    dstDir := filepath.Join("uploads", "items", "details")
    if err := os.MkdirAll(dstDir, 0o755); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create upload directory"})
        return
    }

    ext := strings.ToLower(filepath.Ext(file.Filename))
    filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
    dstPath := filepath.Join(dstDir, filename)

    if err := c.SaveUploadedFile(file, dstPath); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
        return
    }

    // URL yang nanti dipakai di frontend
    publicURL := fmt.Sprintf("/uploads/items/details/%s", filename)

    // update kolom detail_file_url
    itm.DetailFileURL = publicURL
    if err := h.svc.Update(&model.Item{
        ID:           itm.ID,
        Name:         itm.Name,
        Description:  itm.Description,
        Price:        itm.Price,
        ImageURL:     itm.ImageURL,
        DetailFileURL: itm.DetailFileURL,
    }); err != nil {
        _ = os.Remove(dstPath) // rollback file kalau DB gagal
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item with detail file url"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message":        "detail file uploaded",
        "detail_file_url": publicURL,
    })
}

// helper validasi
func isAllowedImage(fh *multipart.FileHeader) bool {
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	return allowed[ext]
}

func isAllowedPDF(fh *multipart.FileHeader) bool {
    ext := strings.ToLower(filepath.Ext(fh.Filename))
    return ext == ".pdf"
}


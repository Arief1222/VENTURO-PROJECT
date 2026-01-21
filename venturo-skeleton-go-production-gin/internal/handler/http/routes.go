package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	issuingFeature "venturo-go-skeleton/features/issuing"
	itemFeature "venturo-go-skeleton/features/item"
	postsFeature "venturo-go-skeleton/features/posts"
	receivingFeature "venturo-go-skeleton/features/receiving"
	supplierFeature "venturo-go-skeleton/features/supplier"
	user_management "venturo-go-skeleton/features/user_management"
	warehouseFeature "venturo-go-skeleton/features/warehouse"
	stock_adjustment "venturo-go-skeleton/features/stock_adjustment"
	checkoutFeature "venturo-go-skeleton/features/checkout"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/pkg/cache"
	"venturo-go-skeleton/pkg/database"
)

// SetupRoutes mendaftarkan seluruh route aplikasi
func SetupRoutes(r *gin.Engine, cfg *config.Config) {
	// Koneksi shared
	db := database.GetDB()
	redisClient := cache.GetRedis()

	// === Static untuk file upload ===
	// Ini penting supaya gambar bisa diakses lewat browser:
	r.Static("/uploads", "./uploads")

	// Route global (/, /health, /test)
	setupGlobalRoutes(r)

	// Versioning: /core/v1
	api := r.Group("/core")
	apiv1 := api.Group("/v1")

	// === User Management (sudah ada) ===
	userMgmt := user_management.NewUserManagementFeature(db, cfg)
	userMgmt.SetupRoutes(apiv1, cfg, redisClient) // akan register auth, users, roles, dll.

	// === Item (fitur baru) ===
	item := itemFeature.NewItemFeature(db)
	item.ItemHandler.RegisterRoutes(apiv1) // -> /core/v1/items, /core/v1/items/:id, /core/v1/items/:id/image

    // ===== posts (fitur baru) =====
    posts := postsFeature.NewPostFeature(db)
    posts.PostHandler.RegisterRoutes(apiv1) // -> /core/v1/posts, /core/v1/posts/:id, dll.

	
	// === Supplier (fitur baru) ===
	supplier := supplierFeature.NewSupplierFeature(db)
	supplier.SupplierHandler.RegisterRoutes(apiv1) // -> /core/v1/suppliers, /core/v1/suppliers/:id, dll.

	// === Warehouse (fitur baru) ===
		// Warehouses (gudang) 🏭
	warehouse := warehouseFeature.NewWarehouseFeature(db)
	warehouse.WarehouseHandler.RegisterRoutes(apiv1)

	// === Receiving (fitur baru) ===
	receiving := receivingFeature.NewReceivingFeature(db)
	receiving.ReceivingHandler.RegisterRoutes(apiv1) // /core/v1/receivings

	// === Issuing (fitur baru) ===
	issuing := issuingFeature.NewIssuingFeature(db)
	issuing.IssuingHandler.RegisterRoutes(apiv1) // /core/v1/issuings	

	// === Stock Adjustment (fitur baru) ===
	stockAdjustment := stock_adjustment.NewStockAdjustmentFeature(db)
	stockAdjustment.SetupRoutes(apiv1, cfg)

	// === Checkout (fitur baru) ===
	checkout := checkoutFeature.NewFeature(db)
	checkout.SetupRoutes(apiv1)
}

// setupGlobalRoutes defines application-level routes (root, health, etc.)
func setupGlobalRoutes(r *gin.Engine) {

    r.GET("/", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "Erlionet Authentication API",
            "version": "1.0.0",
        })
    })

    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status":  "ok",
            "message": "Server is running",
        })
    })

    r.GET("/test", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "Test endpoint works",
            "routes":  "Auth and RBAC routes at /core/v1/",
        })
    })
}

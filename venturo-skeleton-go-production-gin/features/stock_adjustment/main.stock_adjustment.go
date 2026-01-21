package stock_adjustment

import (
	saHttp "venturo-go-skeleton/features/stock_adjustment/http"
	"venturo-go-skeleton/features/stock_adjustment/repository"
	"venturo-go-skeleton/features/stock_adjustment/service"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StockAdjustmentFeature struct {
	db *gorm.DB
}

func NewStockAdjustmentFeature(db *gorm.DB) *StockAdjustmentFeature {
	return &StockAdjustmentFeature{db: db}
}

func (f *StockAdjustmentFeature) SetupRoutes(apiv1 *gin.RouterGroup, cfg *config.Config) {
	repo := repository.NewStockAdjustmentRepository(f.db)
	svc := service.NewStockAdjustmentService(f.db, repo)
	h := saHttp.NewStockAdjustmentHandler(svc)

	// ✅ options
	optRepo := repository.NewOptionsRepository(f.db)
	optSvc := service.NewOptionsService(optRepo)
	optH := saHttp.NewOptionsHandler(optSvc)

	protected := apiv1.Group("/")
	protected.Use(middleware.JWTMiddleware(cfg))

	sa := protected.Group("/stock-adjustments")

	// ✅ dropdown endpoints
	sa.GET("/options/items", middleware.RequirePermission("stock_adjustments.read"), optH.ItemOptions)
sa.GET("/options/warehouses", middleware.RequirePermission("stock_adjustments.read"), optH.WarehouseOptions)

sa.POST("", middleware.RequirePermission("stock_adjustments.create"), h.CreateDraft)
sa.PUT("/:id", middleware.RequirePermission("stock_adjustments.update"), h.UpdateDraft)
sa.DELETE("/:id", middleware.RequirePermission("stock_adjustments.delete"), h.DeleteDraft)
sa.POST("/:id/submit", middleware.RequirePermission("stock_adjustments.submit"), h.Submit)
sa.GET("/mine", middleware.RequirePermission("stock_adjustments.read"), h.ListMine)

sa.GET("/submitted", middleware.RequirePermission("stock_adjustments.approve"), h.ListSubmitted)
sa.POST("/:id/approve", middleware.RequirePermission("stock_adjustments.approve"), h.Approve)
sa.POST("/:id/reject", middleware.RequirePermission("stock_adjustments.reject"), h.Reject)
}
package checkout

import (
    "venturo-go-skeleton/features/checkout/http"
    "venturo-go-skeleton/features/checkout/repository"
    "venturo-go-skeleton/features/checkout/service"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type Feature struct {
    db *gorm.DB
}

func NewFeature(db *gorm.DB) *Feature {
    return &Feature{db: db}
}

func (f *Feature) SetupRoutes(r *gin.RouterGroup) {
    sqlDB, _ := f.db.DB()

    repo := repository.NewCheckoutRepository(sqlDB)
    svc := service.NewCheckoutService(repo)
    handler := http.NewHandler(svc)

    r.POST("/checkout", handler.Checkout)
}

package warehouse

import (
	"gorm.io/gorm"

	warehouseHTTP "venturo-go-skeleton/features/warehouse/http"
	warehouseRepo "venturo-go-skeleton/features/warehouse/repository"
	warehouseSvc  "venturo-go-skeleton/features/warehouse/service"
)

type WarehouseFeature struct {
	WarehouseHandler *warehouseHTTP.WarehouseHandler
}

func NewWarehouseFeature(db *gorm.DB) *WarehouseFeature {
	repo := warehouseRepo.NewWarehouseRepository(db)
	svc  := warehouseSvc.NewWarehouseService(repo)
	h    := warehouseHTTP.NewWarehouseHandler(svc)

	return &WarehouseFeature{
		WarehouseHandler: h,
	}
}

package supplier

import (
    "gorm.io/gorm"

    supplierHTTP    "venturo-go-skeleton/features/supplier/http"
    supplierRepo    "venturo-go-skeleton/features/supplier/repository"
    supplierService "venturo-go-skeleton/features/supplier/service"
)

type SupplierFeature struct {
    SupplierHandler *supplierHTTP.SupplierHandler
}

func NewSupplierFeature(db *gorm.DB) *SupplierFeature {
    repo := supplierRepo.NewSupplierRepository(db)
    svc  := supplierService.NewSupplierService(repo)
    h    := supplierHTTP.NewSupplierHandler(svc)

    return &SupplierFeature{
        SupplierHandler: h,
    }
}

package repository

import (
    "gorm.io/gorm"
    "venturo-go-skeleton/features/supplier/model"
)

type SupplierRepository interface {
    Create(s *model.Supplier) error
    GetAll() ([]model.Supplier, error)
    GetByID(id string) (*model.Supplier, error)
    Update(s *model.Supplier) error
    Delete(id string) error
}

type supplierRepository struct {
    db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) SupplierRepository {
    return &supplierRepository{db: db}
}

func (r *supplierRepository) Create(s *model.Supplier) error {
    return r.db.Create(s).Error
}

func (r *supplierRepository) GetAll() ([]model.Supplier, error) {
    var suppliers []model.Supplier
    err := r.db.Find(&suppliers).Error
    return suppliers, err
}

func (r *supplierRepository) GetByID(id string) (*model.Supplier, error) {
    var supplier model.Supplier
    err := r.db.First(&supplier, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &supplier, nil
}

func (r *supplierRepository) Update(s *model.Supplier) error {
    return r.db.Save(s).Error
}

func (r *supplierRepository) Delete(id string) error {
    return r.db.Delete(&model.Supplier{}, "id = ?", id).Error
}

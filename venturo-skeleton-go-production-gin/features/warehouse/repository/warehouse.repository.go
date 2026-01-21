package repository

import (
	"venturo-go-skeleton/features/warehouse/model"

	"gorm.io/gorm"
)

type WarehouseRepository interface {
	Create(warehouse *model.Warehouse) error
	GetAll() ([]model.Warehouse, error)
	GetByID(id string) (*model.Warehouse, error)
	Update(warehouse *model.Warehouse) error
	Delete(id string) error
}

type warehouseRepository struct {
	db *gorm.DB
}

func NewWarehouseRepository(db *gorm.DB) WarehouseRepository {
	return &warehouseRepository{db: db}
}

func (r *warehouseRepository) Create(warehouse *model.Warehouse) error {
	return r.db.Create(warehouse).Error
}

func (r *warehouseRepository) GetAll() ([]model.Warehouse, error) {
	var warehouses []model.Warehouse
	if err := r.db.Find(&warehouses).Error; err != nil {
		return nil, err
	}
	return warehouses, nil
}

func (r *warehouseRepository) GetByID(id string) (*model.Warehouse, error) {
	var warehouse model.Warehouse
	if err := r.db.Where("id = ?", id).First(&warehouse).Error; err != nil {
		return nil, err
	}
	return &warehouse, nil
}

func (r *warehouseRepository) Update(warehouse *model.Warehouse) error {
	return r.db.Save(warehouse).Error
}

func (r *warehouseRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Warehouse{}).Error
}

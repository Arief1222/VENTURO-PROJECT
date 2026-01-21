package service

import (
	"venturo-go-skeleton/features/warehouse/model"
	"venturo-go-skeleton/features/warehouse/repository"
)

type WarehouseService interface {
	Create(warehouse *model.Warehouse) error
	GetAll() ([]model.Warehouse, error)
	GetByID(id string) (*model.Warehouse, error)
	Update(warehouse *model.Warehouse) error
	Delete(id string) error
}

type warehouseService struct {
	repo repository.WarehouseRepository
}

func NewWarehouseService(r repository.WarehouseRepository) WarehouseService {
	return &warehouseService{repo: r}
}

func (s *warehouseService) Create(warehouse *model.Warehouse) error {
	// di sini bisa tambahkan validasi / business logic
	return s.repo.Create(warehouse)
}

func (s *warehouseService) GetAll() ([]model.Warehouse, error) {
	return s.repo.GetAll()
}

func (s *warehouseService) GetByID(id string) (*model.Warehouse, error) {
	return s.repo.GetByID(id)
}

func (s *warehouseService) Update(warehouse *model.Warehouse) error {
	return s.repo.Update(warehouse)
}

func (s *warehouseService) Delete(id string) error {
	return s.repo.Delete(id)
}

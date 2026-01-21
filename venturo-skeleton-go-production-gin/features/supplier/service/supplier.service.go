package service

import (
    "venturo-go-skeleton/features/supplier/model"
    "venturo-go-skeleton/features/supplier/repository"
)

type SupplierService interface {
    Create(s *model.Supplier) error
    GetAll() ([]model.Supplier, error)
    GetByID(id string) (*model.Supplier, error)
    Update(s *model.Supplier) error
    Delete(id string) error
}

type supplierService struct {
    repo repository.SupplierRepository
}

func NewSupplierService(repo repository.SupplierRepository) SupplierService {
    return &supplierService{repo: repo}
}

func (s *supplierService) Create(supplier *model.Supplier) error {
    return s.repo.Create(supplier)
}

func (s *supplierService) GetAll() ([]model.Supplier, error) {
    return s.repo.GetAll()
}

func (s *supplierService) GetByID(id string) (*model.Supplier, error) {
    return s.repo.GetByID(id)
}

func (s *supplierService) Update(supplier *model.Supplier) error {
    return s.repo.Update(supplier)
}

func (s *supplierService) Delete(id string) error {
    return s.repo.Delete(id)
}

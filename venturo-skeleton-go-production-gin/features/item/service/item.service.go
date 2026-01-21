package service

import (
	"venturo-go-skeleton/features/item/model"
	"venturo-go-skeleton/features/item/repository"
)

type ItemService interface {
	Create(item *model.Item) error
	GetAll() ([]model.Item, error)
	GetByID(id string) (*model.Item, error)
	Update(item *model.Item) error
	Delete(id string) error
}

type itemService struct {
	repo repository.ItemRepository
}

func NewItemService(repo repository.ItemRepository) ItemService {
	return &itemService{repo: repo}
}

func (s *itemService) Create(item *model.Item) error {
	return s.repo.Create(item)
}

func (s *itemService) GetAll() ([]model.Item, error) {
	return s.repo.GetAll()
}

func (s *itemService) GetByID(id string) (*model.Item, error) {
	return s.repo.GetByID(id)
}

func (s *itemService) Update(item *model.Item) error {
	return s.repo.Update(item)
}

func (s *itemService) Delete(id string) error {
	return s.repo.Delete(id)
}

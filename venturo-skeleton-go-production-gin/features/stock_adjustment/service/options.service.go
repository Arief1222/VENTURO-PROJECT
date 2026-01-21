package service

import (
	"context"

	"venturo-go-skeleton/features/stock_adjustment/dto"
	"venturo-go-skeleton/features/stock_adjustment/repository"
)

type OptionsService interface {
	ItemOptions(ctx context.Context, search string) ([]dto.OptionResponse, error)
	WarehouseOptions(ctx context.Context) ([]dto.OptionResponse, error)
}

type optionsService struct {
	repo repository.OptionsRepository
}

func NewOptionsService(repo repository.OptionsRepository) OptionsService {
	return &optionsService{repo: repo}
}

func (s *optionsService) ItemOptions(ctx context.Context, search string) ([]dto.OptionResponse, error) {
	return s.repo.ListItemOptions(ctx, search, 50)
}

func (s *optionsService) WarehouseOptions(ctx context.Context) ([]dto.OptionResponse, error) {
	return s.repo.ListWarehouseOptions(ctx, 100)
}

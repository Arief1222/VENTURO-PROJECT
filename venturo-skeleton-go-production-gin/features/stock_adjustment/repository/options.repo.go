package repository

import (
	"context"

	"gorm.io/gorm"
	"venturo-go-skeleton/features/stock_adjustment/dto"
)

type OptionsRepository interface {
	ListItemOptions(ctx context.Context, search string, limit int) ([]dto.OptionResponse, error)
	ListWarehouseOptions(ctx context.Context, limit int) ([]dto.OptionResponse, error)
}

type optionsRepo struct {
	db *gorm.DB
}

func NewOptionsRepository(db *gorm.DB) OptionsRepository {
	return &optionsRepo{db: db}
}

func (r *optionsRepo) ListItemOptions(ctx context.Context, search string, limit int) ([]dto.OptionResponse, error) {
	if limit <= 0 {
		limit = 50
	}

	q := r.db.WithContext(ctx).
		Table("items").
		Select("id, name").
		Order("name asc").
		Limit(limit)

	if search != "" {
		q = q.Where("name LIKE ?", "%"+search+"%")
	}

	var rows []dto.OptionResponse
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *optionsRepo) ListWarehouseOptions(ctx context.Context, limit int) ([]dto.OptionResponse, error) {
	if limit <= 0 {
		limit = 100
	}

	var rows []dto.OptionResponse
	err := r.db.WithContext(ctx).
		Table("warehouses").
		Select("id, name").
		Order("name asc").
		Limit(limit).
		Scan(&rows).Error

	if err != nil {
		return nil, err
	}
	return rows, nil
}

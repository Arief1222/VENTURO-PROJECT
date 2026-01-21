package utils

import (
	"gorm.io/gorm"
)

// PaginationQuery interface untuk backward compatibility
type PaginationQuery interface {
	GetPage() int
	GetLimit() int
}

// PaginatedResult generic response structure
type PaginatedResult[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Pages int64 `json:"pages"`
}

// Getter methods for interface compatibility
func (p *PaginatedResult[T]) GetData() any {
	return p.Data
}

func (p *PaginatedResult[T]) GetTotal() int64 {
	return p.Total
}

func (p *PaginatedResult[T]) GetPage() int {
	return p.Page
}

func (p *PaginatedResult[T]) GetLimit() int {
	return p.Limit
}

func (p *PaginatedResult[T]) GetPages() int64 {
	return p.Pages
}

// Paginate core GORM scope function untuk pagination
func paginate(page, limit int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// Apply business rules
		if page <= 0 {
			page = 1
		}
		if limit <= 0 {
			limit = 10
		}
		if limit > 100 {
			limit = 100
		}

		offset := (page - 1) * limit
		return db.Offset(offset).Limit(limit)
	}
}

// ExecutePagination executes count dan paginated query dengan optimal performance
func ExecutePagination[T any](
	db *gorm.DB,
	page, limit int,
	result *[]T,
) (*PaginatedResult[T], error) {
	var total int64

	// Normalize parameters menggunakan business rules yang sama
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Count query (without pagination untuk performance)
	countDB := db.Session(&gorm.Session{})
	if err := countDB.Count(&total).Error; err != nil {
		return nil, err
	}

	// Early return jika tidak ada data
	if total == 0 {
		*result = []T{}
		return &PaginatedResult[T]{
			Data:  *result,
			Total: 0,
			Page:  page,
			Limit: limit,
			Pages: 0,
		}, nil
	}

	// Paginated query
	if err := db.Scopes(paginate(page, limit)).Find(result).Error; err != nil {
		return nil, err
	}

	// Calculate total pages
	pages := (total + int64(limit) - 1) / int64(limit)

	return &PaginatedResult[T]{
		Data:  *result,
		Total: total,
		Page:  page,
		Limit: limit,
		Pages: pages,
	}, nil
}

// TransformPaginated helper untuk transforming paginated results
func TransformPaginated[T, R any](
	source *PaginatedResult[T],
	transform func(T) R,
) *PaginatedResult[R] {
	transformed := make([]R, len(source.Data))
	for i, item := range source.Data {
		transformed[i] = transform(item)
	}

	return &PaginatedResult[R]{
		Data:  transformed,
		Total: source.Total,
		Page:  source.Page,
		Limit: source.Limit,
		Pages: source.Pages,
	}
}

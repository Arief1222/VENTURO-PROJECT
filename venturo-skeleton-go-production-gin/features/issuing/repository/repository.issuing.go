package repository

import (
	"gorm.io/gorm"

	"venturo-go-skeleton/features/issuing/model"
	receivingModel "venturo-go-skeleton/features/receiving/model"
)

type IssuingRepository interface {
	Create(trx *model.Issuing) error
	Update(trx *model.Issuing) error
	Delete(id string) error

	FindAll() ([]model.Issuing, error)
	FindByID(id string) (*model.Issuing, error)

	ReplaceItems(trxID string, items []model.IssuingItem) error

	WithTx(fn func(tx *gorm.DB) error) error

	// inventory & movement (punyanya receiving/model)
	GetOrCreateStock(itemID, warehouseID string) (*receivingModel.InventoryStock, error)
	SaveStock(stock *receivingModel.InventoryStock) error
	CreateMovement(mv *receivingModel.StockMovement) error

	// penting untuk isi cost saat POST
	UpdateIssuingItem(it *model.IssuingItem) error
}

type issuingRepo struct {
	db *gorm.DB
}

func NewIssuingRepository(db *gorm.DB) IssuingRepository {
	return &issuingRepo{db: db}
}

// features/issuing/repository/issuing_repository.go (atau repository stock kalau ada)
func (r *issuingRepo) GetStockHPP(itemID, warehouseID string) (float64, error) {
  st, err := r.GetOrCreateStock(itemID, warehouseID)
  if err != nil {
    return 0, err
  }
  return st.HPP, nil
}


func (r *issuingRepo) WithTx(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// ======================= issuing header =======================

func (r *issuingRepo) Create(trx *model.Issuing) error {
	return r.db.Create(trx).Error
}

func (r *issuingRepo) Update(trx *model.Issuing) error {
	return r.db.Save(trx).Error
}

func (r *issuingRepo) Delete(id string) error {
	return r.db.Delete(&model.Issuing{}, "id = ?", id).Error
}

func (r *issuingRepo) FindAll() ([]model.Issuing, error) {
	var list []model.Issuing
	err := r.db.Preload("Items").
		Order("created_at desc").
		Find(&list, "type = ?", "OUT").Error
	return list, err
}

func (r *issuingRepo) FindByID(id string) (*model.Issuing, error) {
	var trx model.Issuing
	err := r.db.Preload("Items").
		First(&trx, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &trx, nil
}

// ======================= issuing items =======================

func (r *issuingRepo) ReplaceItems(trxID string, items []model.IssuingItem) error {
	// hapus item lama
	if err := r.db.Where("transaction_id = ?", trxID).
		Delete(&model.IssuingItem{}).Error; err != nil {
		return err
	}
	// insert baru
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *issuingRepo) UpdateIssuingItem(it *model.IssuingItem) error {
	return r.db.Model(&model.IssuingItem{}).
		Where("id = ?", it.ID).
		Updates(map[string]any{
			"unit_cost":  it.UnitCost,
			"total_cost": it.TotalCost,
		}).Error
}

// ======================= inventory stock =======================

func (r *issuingRepo) GetOrCreateStock(itemID, warehouseID string) (*receivingModel.InventoryStock, error) {
	var st receivingModel.InventoryStock
	err := r.db.First(&st, "item_id = ? AND warehouse_id = ?", itemID, warehouseID).Error
	if err == nil {
		return &st, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// create baru kalau belum ada
	st = receivingModel.InventoryStock{
		ItemID:      itemID,
		WarehouseID: warehouseID,
		Qty:         0,
		HPP:         0,
	}
	if err := r.db.Create(&st).Error; err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *issuingRepo) SaveStock(stock *receivingModel.InventoryStock) error {
	return r.db.Save(stock).Error
}

// ======================= stock movement =======================

func (r *issuingRepo) CreateMovement(mv *receivingModel.StockMovement) error {
	return r.db.Create(mv).Error
}

package repository

import (
	"errors"

	"gorm.io/gorm"
	"venturo-go-skeleton/features/stock_adjustment/model"
)

type StockAdjustmentRepository interface {
	WithTx(fn func(tx *gorm.DB) error) error

	FindByID(id string) (*model.StockAdjustment, error)
	FindMine(createdBy string) ([]model.StockAdjustment, error)
	FindSubmitted() ([]model.StockAdjustment, error)

	ReplaceItemsTx(tx *gorm.DB, docID string, items []model.StockAdjustmentItem) error
	UpdateDocTx(tx *gorm.DB, id string, patch map[string]any) error
	InsertLogTx(tx *gorm.DB, log *model.StockAdjustmentLog) error

	DeleteItemsTx(tx *gorm.DB, stockAdjustmentID string) error
	DeleteDocTx(tx *gorm.DB, id string) error

	UpsertStockTx(tx *gorm.DB, warehouseID, itemID string, qty float64) error
}

type stockAdjustmentRepo struct {
	db *gorm.DB
}

func NewStockAdjustmentRepository(db *gorm.DB) StockAdjustmentRepository {
	return &stockAdjustmentRepo{db: db}
}

func (r *stockAdjustmentRepo) WithTx(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

func (r *stockAdjustmentRepo) FindByID(id string) (*model.StockAdjustment, error) {
	var doc model.StockAdjustment
	if err := r.db.Preload("Items").Where("id = ?", id).First(&doc).Error; err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *stockAdjustmentRepo) FindMine(createdBy string) ([]model.StockAdjustment, error) {
	var rows []model.StockAdjustment
	err := r.db.Where("created_by = ?", createdBy).Order("created_at desc").Find(&rows).Error
	return rows, err
}

func (r *stockAdjustmentRepo) FindSubmitted() ([]model.StockAdjustment, error) {
	var rows []model.StockAdjustment
	err := r.db.Where("status = ?", "SUBMITTED").Order("created_at desc").Find(&rows).Error
	return rows, err
}

func (r *stockAdjustmentRepo) UpdateDocTx(tx *gorm.DB, id string, patch map[string]any) error {
	return tx.Model(&model.StockAdjustment{}).Where("id = ?", id).Updates(patch).Error
}

func (r *stockAdjustmentRepo) ReplaceItemsTx(tx *gorm.DB, docID string, items []model.StockAdjustmentItem) error {
	if err := tx.Where("stock_adjustment_id = ?", docID).Delete(&model.StockAdjustmentItem{}).Error; err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	return tx.Create(&items).Error
}

func (r *stockAdjustmentRepo) InsertLogTx(tx *gorm.DB, log *model.StockAdjustmentLog) error {
	return tx.Create(log).Error
}

func (r *stockAdjustmentRepo) DeleteItemsTx(tx *gorm.DB, stockAdjustmentID string) error {
	return tx.Where("stock_adjustment_id = ?", stockAdjustmentID).Delete(&model.StockAdjustmentItem{}).Error
}

func (r *stockAdjustmentRepo) DeleteDocTx(tx *gorm.DB, id string) error {
	return tx.Where("id = ?", id).Delete(&model.StockAdjustment{}).Error
}

func (r *stockAdjustmentRepo) UpsertStockTx(tx *gorm.DB, warehouseID, itemID string, qty float64) error {
	// inventory_stocks.id juga UUID -> bikin dulu kalau insert baru
	res := tx.Exec(`
		INSERT INTO inventory_stocks (id, item_id, warehouse_id, qty, updated_at)
		VALUES (UUID(), ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE
			qty = VALUES(qty),
			updated_at = NOW()
	`, itemID, warehouseID, qty)
	return res.Error
}

var ErrNotFound = errors.New("not found")

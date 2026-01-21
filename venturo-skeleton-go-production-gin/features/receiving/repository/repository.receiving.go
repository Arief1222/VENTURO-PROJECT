package repository

import (
	"errors"

	"gorm.io/gorm"
	"venturo-go-skeleton/features/receiving/model"
)

type ReceivingRepository interface {
	WithTx(fn func(tx *gorm.DB) error) error

	Create(trx *model.Receiving) error
	Update(trx *model.Receiving) error
	Delete(id string) error
	FindByID(id string) (*model.Receiving, error)
	FindAll() ([]model.Receiving, error)
	ReplaceItems(trxID string, items []model.ReceivingItem) error
	GetOrCreateStock(itemID, warehouseID string) (*model.InventoryStock, error)
	SaveStock(stock *model.InventoryStock) error
	CreateMovement(m *model.StockMovement) error

	// ✅ Tx versions (penting untuk Post)
	FindByIDTx(tx *gorm.DB, id string) (*model.Receiving, error)
	UpdateTx(tx *gorm.DB, trx *model.Receiving) error
	DeleteTx(tx *gorm.DB, id string) error
	ReplaceItemsTx(tx *gorm.DB, trxID string, items []model.ReceivingItem) error
	GetOrCreateStockTx(tx *gorm.DB, itemID, warehouseID string) (*model.InventoryStock, error)
	SaveStockTx(tx *gorm.DB, stock *model.InventoryStock) error
	CreateMovementTx(tx *gorm.DB, m *model.StockMovement) error
}

type receivingRepo struct {
	db *gorm.DB
}

func NewReceivingRepository(db *gorm.DB) ReceivingRepository {
	return &receivingRepo{db: db}
}

func (r *receivingRepo) WithTx(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// ===== Non-Tx wrappers =====
func (r *receivingRepo) Create(trx *model.Receiving) error { return r.db.Create(trx).Error }
func (r *receivingRepo) Update(trx *model.Receiving) error { return r.db.Save(trx).Error }
func (r *receivingRepo) Delete(id string) error           { return r.db.Delete(&model.Receiving{}, "id = ?", id).Error }
func (r *receivingRepo) ReplaceItems(trxID string, items []model.ReceivingItem) error {
	return r.ReplaceItemsTx(r.db, trxID, items)
}
func (r *receivingRepo) FindByID(id string) (*model.Receiving, error) {
	return r.FindByIDTx(r.db, id)
}
func (r *receivingRepo) FindAll() ([]model.Receiving, error) {
    var list []model.Receiving
    err := r.db.
        Preload("Items").               // ✅ INI YANG KURANG
        Where("type = ?", "IN").
        Order("created_at desc").
        Find(&list).Error
    return list, err
}

func (r *receivingRepo) GetOrCreateStock(itemID, warehouseID string) (*model.InventoryStock, error) {
	return r.GetOrCreateStockTx(r.db, itemID, warehouseID)
}
func (r *receivingRepo) SaveStock(stock *model.InventoryStock) error { return r.SaveStockTx(r.db, stock) }
func (r *receivingRepo) CreateMovement(m *model.StockMovement) error { return r.CreateMovementTx(r.db, m) }

// ===== Tx implementations =====
func (r *receivingRepo) FindByIDTx(tx *gorm.DB, id string) (*model.Receiving, error) {
	var trx model.Receiving
	if err := tx.Preload("Items").First(&trx, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &trx, nil
}

func (r *receivingRepo) UpdateTx(tx *gorm.DB, trx *model.Receiving) error {
	return tx.Save(trx).Error
}

func (r *receivingRepo) DeleteTx(tx *gorm.DB, id string) error {
	return tx.Delete(&model.Receiving{}, "id = ?", id).Error
}

func (r *receivingRepo) ReplaceItemsTx(tx *gorm.DB, trxID string, items []model.ReceivingItem) error {
	if err := tx.Where("transaction_id = ?", trxID).Delete(&model.ReceivingItem{}).Error; err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	return tx.Create(&items).Error
}

func (r *receivingRepo) GetOrCreateStockTx(tx *gorm.DB, itemID, warehouseID string) (*model.InventoryStock, error) {
	var s model.InventoryStock
	err := tx.First(&s, "item_id = ? AND warehouse_id = ?", itemID, warehouseID).Error
	if err == nil {
		return &s, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// ✅ default HPP = 0
	s = model.InventoryStock{
		ID:          "", // diisi di service (uuid)
		ItemID:      itemID,
		WarehouseID: warehouseID,
		Qty:         0,
		HPP:         0,
	}
	return &s, nil
}

func (r *receivingRepo) SaveStockTx(tx *gorm.DB, stock *model.InventoryStock) error {
	if stock.ID == "" {
		return tx.Create(stock).Error
	}
	return tx.Save(stock).Error
}

func (r *receivingRepo) CreateMovementTx(tx *gorm.DB, m *model.StockMovement) error {
	return tx.Create(m).Error
}

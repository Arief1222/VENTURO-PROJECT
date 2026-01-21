package model

import "time"

type ReceivingStatus string
type ReceivingType string

const (
	ReceivingTypeIN ReceivingType = "IN"

	StatusDraft     ReceivingStatus = "DRAFT"
	StatusPosted    ReceivingStatus = "POSTED"
	StatusCancelled ReceivingStatus = "CANCELLED"
)

// Header = inventory_transactions (type=IN)
type Receiving struct {
	ID   string    `gorm:"type:char(36);primaryKey" json:"id"`
	Code string    `gorm:"type:varchar(50);uniqueIndex" json:"code"`
	Type string    `gorm:"type:varchar(20);not null" json:"type"` // always "IN"
	Date time.Time `gorm:"type:date;not null" json:"date"`

	WarehouseToID *string `gorm:"type:char(36)" json:"warehouse_to_id"`
	SupplierID    *string `gorm:"type:char(36)" json:"supplier_id"`
	Description   *string `gorm:"type:text" json:"description"`
	Status        string  `gorm:"type:varchar(20);not null" json:"status"` // DRAFT/POSTED/CANCELLED

	CreatedBy  string  `gorm:"type:char(36);not null" json:"created_by"`
	ApprovedBy *string `gorm:"type:char(36)" json:"approved_by"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	Items []ReceivingItem `gorm:"foreignKey:TransactionID;references:ID" json:"items"`
}

// Detail = inventory_transaction_items
type ReceivingItem struct {
	ID            string  `gorm:"type:char(36);primaryKey" json:"id"`
	TransactionID string  `gorm:"type:char(36);index;not null" json:"transaction_id"`
	ItemID        string  `gorm:"type:char(36);not null" json:"item_id"`
	Qty           float64 `gorm:"type:decimal(18,2);not null" json:"qty"`
	UnitCost      float64 `gorm:"type:decimal(18,2);not null;default:0" json:"unit_cost"`
	TotalCost     float64 `gorm:"type:decimal(18,2);not null;default:0" json:"total_cost"`
	Note          *string `gorm:"type:varchar(191)" json:"note"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// Stock = inventory_stocks
type InventoryStock struct {
	ID          string  `gorm:"type:char(36);primaryKey"`
	ItemID      string  `gorm:"type:char(36);not null;index"`
	WarehouseID string  `gorm:"type:char(36);not null;index"`
	Qty         float64 `gorm:"type:decimal(18,2);not null;default:0"`
	HPP         float64 `gorm:"type:decimal(18,2);not null;default:0"`
}

// Movement = inventory_stock_movements
type StockMovement struct {
	ID                string  `gorm:"type:char(36);primaryKey"`
	ItemID            string  `gorm:"type:char(36);not null;index"`
	WarehouseID       string  `gorm:"type:char(36);not null;index"`
	TransactionID     string  `gorm:"type:char(36);not null;index"`
	TransactionItemID string  `gorm:"type:char(36);not null"`
	Direction         string  `gorm:"type:varchar(10);not null"` // IN/OUT
	Qty               float64 `gorm:"type:decimal(18,2);not null"`
	QtyBefore         float64 `gorm:"type:decimal(18,2);not null"`
	QtyAfter          float64 `gorm:"type:decimal(18,2);not null"`
	CreatedAt         time.Time
}

// paksa mapping ke tabel inventory_...

func (Receiving) TableName() string {
	return "inventory_transactions"
}

func (ReceivingItem) TableName() string {
	return "inventory_transaction_items"
}

func (InventoryStock) TableName() string {
	return "inventory_stocks"
}

func (StockMovement) TableName() string {
	return "inventory_stock_movements"
}

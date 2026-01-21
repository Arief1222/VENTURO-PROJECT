package model

import "time"

type IssuingStatus string
type IssuingType string

const (
	IssuingTypeOUT IssuingType = "OUT"

	StatusDraft     IssuingStatus = "DRAFT"
	StatusPosted    IssuingStatus = "POSTED"
	StatusCancelled IssuingStatus = "CANCELLED"
)

// Header = inventory_transactions (type=OUT)
type Issuing struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	Code          string    `gorm:"type:varchar(50);uniqueIndex" json:"code"`
	Type          string    `gorm:"type:varchar(20);not null" json:"type"` // always "OUT"
	Date          time.Time `gorm:"type:date;not null" json:"date"`

	WarehouseFromID *string `gorm:"type:char(36)" json:"warehouse_from_id"`
	Description     *string `gorm:"type:text" json:"description"`
	Status          string  `gorm:"type:varchar(20);not null" json:"status"` // DRAFT/POSTED/CANCELLED

	CreatedBy  string  `gorm:"type:char(36);not null" json:"created_by"`
	ApprovedBy *string `gorm:"type:char(36)" json:"approved_by"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	Items []IssuingItem `gorm:"foreignKey:TransactionID;references:ID" json:"items"`
}

// Detail = inventory_transaction_items (sama tabel dgn receiving)
type IssuingItem struct {
	ID            string   `gorm:"type:char(36);primaryKey" json:"id"`
	TransactionID string   `gorm:"type:char(36);index;not null" json:"transaction_id"`
	ItemID        string   `gorm:"type:char(36);not null" json:"item_id"`
	Qty           float64  `gorm:"type:decimal(18,2);not null" json:"qty"`

	// ✅ WAJIB ADA (COGS)
	UnitCost  float64 `gorm:"type:decimal(18,2);not null;default:0" json:"unit_cost"`
	TotalCost float64 `gorm:"type:decimal(18,2);not null;default:0" json:"total_cost"`

	Note      *string   `gorm:"type:varchar(191)" json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

func (Issuing) TableName() string {
	return "inventory_transactions"
}

func (IssuingItem) TableName() string {
	return "inventory_transaction_items"
}

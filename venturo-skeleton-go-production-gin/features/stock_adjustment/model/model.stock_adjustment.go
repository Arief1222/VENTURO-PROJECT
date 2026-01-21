package model

import "time"

type StockAdjustment struct {
	ID          string `gorm:"type:char(36);primaryKey" json:"id"`
	Code        string `gorm:"type:varchar(50);uniqueIndex" json:"code"`
	WarehouseID string `gorm:"type:char(36);not null" json:"warehouse_id"`

	Status string `gorm:"type:enum('DRAFT','SUBMITTED','APPROVED','REJECTED');not null;default:'DRAFT'" json:"status"`

	Reason string `gorm:"type:text" json:"reason"`
	Note   string `gorm:"type:text" json:"note"`

	CreatedBy string    `gorm:"type:char(36);not null" json:"created_by"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	SubmittedAt *time.Time `json:"submitted_at"`

	ApprovedBy *string    `gorm:"type:char(36)" json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`

	RejectedBy   *string    `gorm:"type:char(36)" json:"rejected_by"`
	RejectedAt   *time.Time `json:"rejected_at"`
	RejectReason string     `gorm:"type:text" json:"reject_reason"`

	Items []StockAdjustmentItem `gorm:"foreignKey:StockAdjustmentID;references:ID" json:"items,omitempty"`
}

func (StockAdjustment) TableName() string { return "stock_adjustments" }

type StockAdjustmentItem struct {
	ID                string `gorm:"type:char(36);primaryKey" json:"id"`
	StockAdjustmentID string `gorm:"type:char(36);not null;index" json:"stock_adjustment_id"`
	ItemID            string `gorm:"type:char(36);not null" json:"item_id"`

	StockSystem   float64 `gorm:"type:decimal(18,2);not null;default:0" json:"stock_system"`
	StockPhysical float64 `gorm:"type:decimal(18,2);not null;default:0" json:"stock_physical"`
	Difference    float64 `gorm:"type:decimal(18,2);not null;default:0" json:"difference"`

	Reason string `gorm:"type:text" json:"reason"`
	Note   string `gorm:"type:text" json:"note"`
}

func (StockAdjustmentItem) TableName() string { return "stock_adjustment_items" }

type StockAdjustmentLog struct {
	ID                string    `gorm:"type:char(36);primaryKey" json:"id"`
	StockAdjustmentID string    `gorm:"type:char(36);not null;index" json:"stock_adjustment_id"`
	Action            string    `gorm:"type:varchar(30);not null" json:"action"`
	Note              string    `gorm:"type:text" json:"note"`
	ActorID           string    `gorm:"type:char(36);not null" json:"actor_id"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (StockAdjustmentLog) TableName() string { return "stock_adjustment_logs" }

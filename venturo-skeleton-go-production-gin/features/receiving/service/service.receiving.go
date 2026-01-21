package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"venturo-go-skeleton/features/receiving/model"
	"venturo-go-skeleton/features/receiving/repository"
)

type CreateReceivingRequest struct {
	Date        string              `json:"date"`
	WarehouseID string              `json:"warehouse_id"`
	SupplierID  *string             `json:"supplier_id"`
	Description *string             `json:"description"`
	Items       []CreateReceivingItem `json:"items"`
}

type CreateReceivingItem struct {
	ItemID   string   `json:"item_id"`
	Qty      float64  `json:"qty"`
	UnitCost float64  `json:"unit_cost"`
	Note     *string  `json:"note"`
}

type ReceivingService interface {
	CreateDraft(req CreateReceivingRequest, createdBy string) (*model.Receiving, error)
	UpdateDraft(id string, req CreateReceivingRequest) error
	GetAll() ([]model.Receiving, error)
	GetByID(id string) (*model.Receiving, error)
	DeleteDraft(id string) error
	Post(id string, approvedBy string) error
}

type receivingService struct {
	repo repository.ReceivingRepository
	db   *gorm.DB
}

func NewReceivingService(repo repository.ReceivingRepository, db *gorm.DB) ReceivingService {
	return &receivingService{repo: repo, db: db}
}

// ===== helper aggregate for HPP =====
type aggLine struct {
	ItemID    string
	Qty       float64
	TotalCost float64
}

func aggregate(items []model.ReceivingItem) []aggLine {
	m := map[string]*aggLine{}
	for _, it := range items {
		if _, ok := m[it.ItemID]; !ok {
			m[it.ItemID] = &aggLine{ItemID: it.ItemID}
		}
		m[it.ItemID].Qty += it.Qty

		tc := it.TotalCost
		if tc == 0 {
			tc = it.Qty * it.UnitCost
		}
		m[it.ItemID].TotalCost += tc
	}

	out := make([]aggLine, 0, len(m))
	for _, v := range m {
		out = append(out, *v)
	}
	return out
}

// ======================================================================
// CREATE DRAFT
// ======================================================================
func (s *receivingService) CreateDraft(req CreateReceivingRequest, createdBy string) (*model.Receiving, error) {
	if req.WarehouseID == "" {
		return nil, errors.New("warehouse_id is required")
	}
	if len(req.Items) == 0 {
		return nil, errors.New("items is required")
	}

	dt, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}

	id := uuid.NewString()
	code := fmt.Sprintf("INV-IN-%s", time.Now().Format("20060102150405"))

	whTo := req.WarehouseID
	trx := &model.Receiving{
		ID:            id,
		Code:          code,
		Type:          "IN",
		Date:          dt,
		WarehouseToID: &whTo,
		SupplierID:    req.SupplierID,
		Description:   req.Description,
		Status:        string(model.StatusDraft),
		CreatedBy:     createdBy,
	}

	items := make([]model.ReceivingItem, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ItemID == "" || it.Qty <= 0 {
			return nil, errors.New("each item must have item_id and qty > 0")
		}
		if it.UnitCost < 0 {
			return nil, errors.New("unit_cost must be >= 0")
		}

		items = append(items, model.ReceivingItem{
			ID:            uuid.NewString(),
			TransactionID: trx.ID,
			ItemID:        it.ItemID,
			Qty:           it.Qty,
			UnitCost:      it.UnitCost,
			TotalCost:     it.Qty * it.UnitCost,
			Note:          it.Note,
		})
	}
	trx.Items = items

	if err := s.repo.Create(trx); err != nil {
		return nil, err
	}
	return trx, nil
}

// ======================================================================
// UPDATE DRAFT
// ======================================================================
func (s *receivingService) UpdateDraft(id string, req CreateReceivingRequest) error {
	trx, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if trx.Status != string(model.StatusDraft) {
		return errors.New("only DRAFT can be updated")
	}

	dt, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return errors.New("invalid date format, use YYYY-MM-DD")
	}

	whTo := req.WarehouseID
	trx.Date = dt
	trx.WarehouseToID = &whTo
	trx.SupplierID = req.SupplierID
	trx.Description = req.Description

	if err := s.repo.Update(trx); err != nil {
		return err
	}

	newItems := make([]model.ReceivingItem, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ItemID == "" || it.Qty <= 0 {
			return errors.New("each item must have item_id and qty > 0")
		}
		if it.UnitCost < 0 {
			return errors.New("unit_cost must be >= 0")
		}

		newItems = append(newItems, model.ReceivingItem{
			ID:            uuid.NewString(),
			TransactionID: trx.ID,
			ItemID:        it.ItemID,
			Qty:           it.Qty,
			UnitCost:      it.UnitCost,
			TotalCost:     it.Qty * it.UnitCost,
			Note:          it.Note,
		})
	}

	return s.repo.ReplaceItems(trx.ID, newItems)
}

func (s *receivingService) GetAll() ([]model.Receiving, error) {
	return s.repo.FindAll()
}

func (s *receivingService) GetByID(id string) (*model.Receiving, error) {
	return s.repo.FindByID(id)
}

func (s *receivingService) DeleteDraft(id string) error {
	trx, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if trx.Status != string(model.StatusDraft) {
		return errors.New("only DRAFT can be deleted")
	}
	return s.repo.Delete(id)
}

// ======================================================================
// POST (Update stock + HPP moving average + movements)
// ======================================================================
func (s *receivingService) Post(id string, approvedBy string) error {
	return s.repo.WithTx(func(tx *gorm.DB) error {
		trxData, err := s.repo.FindByID(id)
		if err != nil {
			return err
		}
		if trxData.Status != string(model.StatusDraft) {
			return errors.New("only DRAFT can be posted")
		}
		if trxData.WarehouseToID == nil || *trxData.WarehouseToID == "" {
			return errors.New("warehouse_to_id is required")
		}
		if len(trxData.Items) == 0 {
			return errors.New("transaction has no items")
		}

		whID := *trxData.WarehouseToID

		// ============ 1) Update stock + HPP per item (aggregate) ============
		lines := aggregate(trxData.Items)

		// running qty per item untuk movement yang akurat
		runningMap := map[string]float64{}

		for _, ln := range lines {
			if ln.Qty <= 0 {
				return errors.New("invalid qty")
			}

			stock, err := s.repo.GetOrCreateStock(ln.ItemID, whID)
			if err != nil {
				return err
			}
			if stock.ID == "" {
				stock.ID = uuid.NewString()
			}

			beforeQty := stock.Qty
			beforeHPP := stock.HPP

			afterQty := beforeQty + ln.Qty
			if afterQty <= 0 {
				return errors.New("invalid stock qty after")
			}

			// moving average HPP
			var afterHPP float64
			if beforeQty == 0 {
				afterHPP = ln.TotalCost / ln.Qty
			} else {
				afterHPP = ((beforeQty * beforeHPP) + ln.TotalCost) / afterQty
			}

			stock.Qty = afterQty
			stock.HPP = afterHPP

			if err := s.repo.SaveStock(stock); err != nil {
				return err
			}

			// set running start untuk movement per item
			runningMap[ln.ItemID] = beforeQty
		}

		// ============ 2) Create movements per line item (QtyBefore/After akurat) ============
		for _, line := range trxData.Items {
			prev := runningMap[line.ItemID]
			after := prev + line.Qty

			mv := &model.StockMovement{
				ID:                uuid.NewString(),
				ItemID:            line.ItemID,
				WarehouseID:       whID,
				TransactionID:     trxData.ID,
				TransactionItemID: line.ID,
				Direction:         "IN",
				Qty:               line.Qty,
				QtyBefore:         prev,
				QtyAfter:          after,
				CreatedAt:         time.Now(),
			}

			if err := s.repo.CreateMovement(mv); err != nil {
				return err
			}

			// update running
			runningMap[line.ItemID] = after
		}

		// ============ 3) Update status ============
		trxData.Status = string(model.StatusPosted)
		trxData.ApprovedBy = &approvedBy
		return s.repo.Update(trxData)
	})
}

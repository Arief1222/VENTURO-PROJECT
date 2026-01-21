package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"venturo-go-skeleton/features/issuing/model"
	"venturo-go-skeleton/features/issuing/repository"
	receivingModel "venturo-go-skeleton/features/receiving/model"
)

type CreateIssuingRequest struct {
	Date        string             `json:"date"`
	WarehouseID string             `json:"warehouse_id"` // warehouse_from_id
	Description *string            `json:"description"`
	Items       []CreateIssuingItem `json:"items"`
}

type CreateIssuingItem struct {
	ItemID string  `json:"item_id"`
	Qty    float64 `json:"qty"`
	Note   *string `json:"note"`
}

type IssuingService interface {
	CreateDraft(req CreateIssuingRequest, createdBy string) (*model.Issuing, error)
	UpdateDraft(id string, req CreateIssuingRequest) error
	GetAll() ([]model.Issuing, error)
	GetByID(id string) (*model.Issuing, error)
	DeleteDraft(id string) error
	Post(id string, approvedBy string) error
}

type issuingService struct {
	repo repository.IssuingRepository
	db   *gorm.DB
}

func NewIssuingService(repo repository.IssuingRepository, db *gorm.DB) IssuingService {
	return &issuingService{repo: repo, db: db}
}

// ======================= CRUD draft =======================

func (s *issuingService) CreateDraft(req CreateIssuingRequest, createdBy string) (*model.Issuing, error) {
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
	code := fmt.Sprintf("INV-OUT-%s", time.Now().Format("20060102150405"))

	whFrom := req.WarehouseID
	trx := &model.Issuing{
		ID:              id,
		Code:            code,
		Type:            "OUT",
		Date:            dt,
		WarehouseFromID: &whFrom,
		Description:     req.Description,
		Status:          string(model.StatusDraft),
		CreatedBy:       createdBy,
	}

	items := make([]model.IssuingItem, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ItemID == "" || it.Qty <= 0 {
			return nil, errors.New("each item must have item_id and qty > 0")
		}
		items = append(items, model.IssuingItem{
			ID:            uuid.NewString(),
			TransactionID: trx.ID,
			ItemID:        it.ItemID,
			Qty:           it.Qty,
			UnitCost:      0, // diisi saat POST pakai HPP
			TotalCost:     0, // diisi saat POST
			Note:          it.Note,
		})
	}
	trx.Items = items

	if err := s.repo.Create(trx); err != nil {
		return nil, err
	}
	return trx, nil
}

func (s *issuingService) UpdateDraft(id string, req CreateIssuingRequest) error {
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

	whFrom := req.WarehouseID
	trx.Date = dt
	trx.WarehouseFromID = &whFrom
	trx.Description = req.Description

	if err := s.repo.Update(trx); err != nil {
		return err
	}

	newItems := make([]model.IssuingItem, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ItemID == "" || it.Qty <= 0 {
			return errors.New("each item must have item_id and qty > 0")
		}
		newItems = append(newItems, model.IssuingItem{
			ID:            uuid.NewString(),
			TransactionID: trx.ID,
			ItemID:        it.ItemID,
			Qty:           it.Qty,
			UnitCost:      0,
			TotalCost:     0,
			Note:          it.Note,
		})
	}
	return s.repo.ReplaceItems(trx.ID, newItems)
}

func (s *issuingService) GetAll() ([]model.Issuing, error) {
	return s.repo.FindAll()
}

func (s *issuingService) GetByID(id string) (*model.Issuing, error) {
	return s.repo.FindByID(id)
}

func (s *issuingService) DeleteDraft(id string) error {
	trx, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if trx.Status != string(model.StatusDraft) {
		return errors.New("only DRAFT can be deleted")
	}
	return s.repo.Delete(id)
}

// ======================= POST OUT (COGS avg dari HPP) =======================

func (s *issuingService) Post(id string, approvedBy string) error {
	return s.repo.WithTx(func(tx *gorm.DB) error {
		txRepo := repository.NewIssuingRepository(tx)

		trxData, err := txRepo.FindByID(id)
		if err != nil {
			return err
		}

		if trxData.Status != string(model.StatusDraft) {
			return errors.New("only DRAFT can be posted")
		}
		if trxData.WarehouseFromID == nil || *trxData.WarehouseFromID == "" {
			return errors.New("warehouse_from_id is required")
		}
		if len(trxData.Items) == 0 {
			return errors.New("transaction has no items")
		}

		whID := *trxData.WarehouseFromID

		// 1) aggregate kebutuhan qty per item
		needMap := map[string]float64{}
		for _, it := range trxData.Items {
			if it.ItemID == "" || it.Qty <= 0 {
				return errors.New("each item must have item_id and qty > 0")
			}
			needMap[it.ItemID] += it.Qty
		}

		stockMap := map[string]*receivingModel.InventoryStock{}
		running := map[string]float64{}

		// 2) load stock & validasi cukup
		for itemID, needQty := range needMap {
			st, err := txRepo.GetOrCreateStock(itemID, whID)
			if err != nil {
				return err
			}
			if st.Qty < needQty {
				return fmt.Errorf("stock not enough for item %s (need %.2f, have %.2f)", itemID, needQty, st.Qty)
			}
			stockMap[itemID] = st
			running[itemID] = st.Qty
		}

		// 3) isi cost + movement OUT + kurangi qty
		for i := range trxData.Items {
			line := &trxData.Items[i]
			st := stockMap[line.ItemID]

			// COGS average: ambil HPP current
			unit := st.HPP
			total := line.Qty * unit

			line.UnitCost = unit
			line.TotalCost = total

			// simpan ke issuing_items
			if err := txRepo.UpdateIssuingItem(line); err != nil {
				return err
			}

			before := running[line.ItemID]
			after := before - line.Qty

			mv := &receivingModel.StockMovement{
				ID:                uuid.NewString(),
				ItemID:             line.ItemID,
				WarehouseID:        whID,
				TransactionID:      trxData.ID,
				TransactionItemID:  line.ID,
				Direction:          "OUT",
				Qty:                line.Qty,
				QtyBefore:          before,
				QtyAfter:           after,
				CreatedAt:          time.Now(),
			}

			if err := txRepo.CreateMovement(mv); err != nil {
				return err
			}

			running[line.ItemID] = after
			st.Qty = after // HPP tidak berubah saat OUT
		}

		// 4) save stock
		for _, st := range stockMap {
			if err := txRepo.SaveStock(st); err != nil {
				return err
			}
		}

		// 5) update header
		trxData.Status = string(model.StatusPosted)
		trxData.ApprovedBy = &approvedBy
		return txRepo.Update(trxData)
	})
}

package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"venturo-go-skeleton/features/stock_adjustment/model"
	"venturo-go-skeleton/features/stock_adjustment/repository"
)

type CreateItem struct {
	ItemID        string  `json:"item_id" binding:"required"`
	StockSystem   float64 `json:"stock_system"`
	StockPhysical float64 `json:"stock_physical"`
	Reason        string  `json:"reason"`
	Note          string  `json:"note"`
}

type CreateDraftRequest struct {
	WarehouseID string       `json:"warehouse_id" binding:"required"`
	Reason      string       `json:"reason"`
	Note        string       `json:"note"`
	Items       []CreateItem `json:"items" binding:"required,min=1"`
}

type UpdateDraftRequest struct {
	Reason string       `json:"reason"`
	Note   string       `json:"note"`
	Items  []CreateItem `json:"items" binding:"required,min=1"`
}

type RejectRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type StockAdjustmentService interface {
	CreateDraft(ctx context.Context, userID string, req CreateDraftRequest) (*model.StockAdjustment, error)
	UpdateDraft(ctx context.Context, userID string, id string, req UpdateDraftRequest) (*model.StockAdjustment, error)
	Submit(ctx context.Context, userID string, id string) (*model.StockAdjustment, error)
	DeleteDraft(ctx context.Context, userID string, id string) error

	Approve(ctx context.Context, approverID string, id string) (*model.StockAdjustment, error)
	Reject(ctx context.Context, approverID string, id string, reason string) (*model.StockAdjustment, error)

	ListMine(ctx context.Context, userID string) ([]model.StockAdjustment, error)
	ListSubmitted(ctx context.Context) ([]model.StockAdjustment, error)
}

type stockAdjustmentService struct {
	db   *gorm.DB
	repo repository.StockAdjustmentRepository
}

func NewStockAdjustmentService(db *gorm.DB, repo repository.StockAdjustmentRepository) StockAdjustmentService {
	return &stockAdjustmentService{db: db, repo: repo}
}

func (s *stockAdjustmentService) CreateDraft(ctx context.Context, userID string, req CreateDraftRequest) (*model.StockAdjustment, error) {
	if userID == "" {
		return nil, fmt.Errorf("unauthorized")
	}

	docID := uuid.NewString()
	code := fmt.Sprintf("SA-%d", time.Now().UnixNano())

	doc := &model.StockAdjustment{
		ID:          docID,
		Code:        code,
		WarehouseID: req.WarehouseID,
		Status:      "DRAFT",
		Reason:      req.Reason,
		Note:        req.Note,
		CreatedBy:   userID,
	}

	items := make([]model.StockAdjustmentItem, 0, len(req.Items))
	for _, it := range req.Items {
		diff := it.StockPhysical - it.StockSystem
		items = append(items, model.StockAdjustmentItem{
			ID:                uuid.NewString(),
			StockAdjustmentID: docID,
			ItemID:            it.ItemID,
			StockSystem:       it.StockSystem,
			StockPhysical:     it.StockPhysical,
			Difference:        diff,
			Reason:            it.Reason,
			Note:              it.Note,
		})
	}

	err := s.repo.WithTx(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(doc).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Create(&items).Error; err != nil {
			return err
		}
		return s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: docID,
			Action:            "CREATE",
			ActorID:           userID,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(docID)
}

func (s *stockAdjustmentService) UpdateDraft(ctx context.Context, userID string, id string, req UpdateDraftRequest) (*model.StockAdjustment, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if doc.CreatedBy != userID {
		return nil, fmt.Errorf("forbidden")
	}
	if doc.Status != "DRAFT" {
		return nil, fmt.Errorf("only DRAFT can be updated")
	}

	items := make([]model.StockAdjustmentItem, 0, len(req.Items))
	for _, it := range req.Items {
		diff := it.StockPhysical - it.StockSystem
		items = append(items, model.StockAdjustmentItem{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			ItemID:            it.ItemID,
			StockSystem:       it.StockSystem,
			StockPhysical:     it.StockPhysical,
			Difference:        diff,
			Reason:            it.Reason,
			Note:              it.Note,
		})
	}

	err = s.repo.WithTx(func(tx *gorm.DB) error {
		if err := s.repo.UpdateDocTx(tx, id, map[string]any{
			"reason": req.Reason,
			"note":   req.Note,
		}); err != nil {
			return err
		}
		if err := s.repo.ReplaceItemsTx(tx, id, items); err != nil {
			return err
		}
		return s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			Action:            "UPDATE",
			ActorID:           userID,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

func (s *stockAdjustmentService) Submit(ctx context.Context, userID string, id string) (*model.StockAdjustment, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if doc.CreatedBy != userID {
		return nil, fmt.Errorf("forbidden")
	}
	if doc.Status != "DRAFT" {
		return nil, fmt.Errorf("only DRAFT can be submitted")
	}

	now := time.Now()
	err = s.repo.WithTx(func(tx *gorm.DB) error {
		if err := s.repo.UpdateDocTx(tx, id, map[string]any{
			"status":       "SUBMITTED",
			"submitted_at": &now,
		}); err != nil {
			return err
		}
		return s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			Action:            "SUBMIT",
			ActorID:           userID,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

func (s *stockAdjustmentService) Approve(ctx context.Context, approverID string, id string) (*model.StockAdjustment, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if doc.Status != "SUBMITTED" {
		return nil, fmt.Errorf("only SUBMITTED can be approved")
	}

	now := time.Now()
	err = s.repo.WithTx(func(tx *gorm.DB) error {
		if err := s.repo.UpdateDocTx(tx, id, map[string]any{
			"status":      "APPROVED",
			"approved_by": &approverID,
			"approved_at": &now,
		}); err != nil {
			return err
		}

		for _, it := range doc.Items {
			if err := s.repo.UpsertStockTx(tx, doc.WarehouseID, it.ItemID, it.StockPhysical); err != nil {
				return err
			}
		}

		return s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			Action:            "APPROVE",
			ActorID:           approverID,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

func (s *stockAdjustmentService) Reject(ctx context.Context, approverID string, id string, reason string) (*model.StockAdjustment, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if doc.Status != "SUBMITTED" {
		return nil, fmt.Errorf("only SUBMITTED can be rejected")
	}

	now := time.Now()
	err = s.repo.WithTx(func(tx *gorm.DB) error {
		if err := s.repo.UpdateDocTx(tx, id, map[string]any{
			"status":        "REJECTED",
			"rejected_by":   &approverID,
			"rejected_at":   &now,
			"reject_reason": reason,
		}); err != nil {
			return err
		}
		return s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			Action:            "REJECT",
			Note:              reason,
			ActorID:           approverID,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

func (s *stockAdjustmentService) DeleteDraft(ctx context.Context, userID string, id string) error {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if doc.CreatedBy != userID {
		return fmt.Errorf("forbidden")
	}
	if doc.Status != "DRAFT" {
		return fmt.Errorf("only DRAFT can be deleted")
	}

	return s.repo.WithTx(func(tx *gorm.DB) error {
		if err := s.repo.DeleteItemsTx(tx, id); err != nil {
			return err
		}
		if err := s.repo.InsertLogTx(tx, &model.StockAdjustmentLog{
			ID:                uuid.NewString(),
			StockAdjustmentID: id,
			Action:            "DELETE",
			ActorID:           userID,
		}); err != nil {
			return err
		}
		return s.repo.DeleteDocTx(tx, id)
	})
}

func (s *stockAdjustmentService) ListMine(ctx context.Context, userID string) ([]model.StockAdjustment, error) {
	return s.repo.FindMine(userID)
}

func (s *stockAdjustmentService) ListSubmitted(ctx context.Context) ([]model.StockAdjustment, error) {
	return s.repo.FindSubmitted()
}

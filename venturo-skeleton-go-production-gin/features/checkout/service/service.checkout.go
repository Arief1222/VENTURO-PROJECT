// features/checkout/service/service.checkout.go

package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"venturo-go-skeleton/features/checkout/model"
	"venturo-go-skeleton/features/checkout/repository"
)

type CheckoutItemInput struct {
	ItemID int64
	Name   string
	Price  float64
	Qty    int
}

type CheckoutService interface {
	Checkout(
		ctx context.Context,
		userID *int64,
		paymentMethod string,
		items []CheckoutItemInput,
		payments []model.CheckoutPayment,
	) (string, error)
}

type checkoutService struct {
	repo repository.CheckoutRepository
}

func NewCheckoutService(repo repository.CheckoutRepository) CheckoutService {
	return &checkoutService{repo: repo}
}

func (s *checkoutService) Checkout(
	ctx context.Context,
	userID *int64,
	paymentMethod string,
	items []CheckoutItemInput,
	payments []model.CheckoutPayment,
) (string, error) {

	checkoutID := uuid.New().String()
	total := 0.0

	fmt.Printf("🔧 Service: Generated checkoutID=%s\n", checkoutID)

	for _, it := range items {
		total += it.Price * float64(it.Qty)
	}

	fmt.Printf("🔧 Service: Total amount=%.2f\n", total)

	session := &model.CheckoutSession{
		ID:            checkoutID,
		UserID:        userID,
		PaymentMethod: paymentMethod,
		TotalAmount:   total,
		Status:        "pending",
	}

	fmt.Printf("🔧 Service: Creating session...\n")
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	fmt.Printf("🔧 Service: Adding items...\n")
	for i, it := range items {
		item := &model.CheckoutItem{
			CheckoutID: checkoutID,
			ItemID:     it.ItemID,
			ItemName:   it.Name,
			Price:      it.Price,
			Qty:        it.Qty,
			Subtotal:   it.Price * float64(it.Qty),
		}

		fmt.Printf("  Adding item[%d]: ID=%d, Name=%s\n", i, it.ItemID, it.Name)
		if err := s.repo.AddItem(ctx, item); err != nil {
			return "", fmt.Errorf("failed to add item %d: %w", it.ItemID, err)
		}

		fmt.Printf("  Decreasing stock for item %d by %d\n", it.ItemID, it.Qty)
		if err := s.repo.DecreaseStock(ctx, it.ItemID, it.Qty); err != nil {
			return "", fmt.Errorf("failed to decrease stock for item %d: %w", it.ItemID, err)
		}
	}

	fmt.Printf("🔧 Service: Adding payments...\n")
	for i, p := range payments {
		p.CheckoutID = checkoutID
		fmt.Printf("  Adding payment[%d]: Method=%s, Amount=%.2f\n", i, p.Method, p.Amount)
		if err := s.repo.AddPayment(ctx, &p); err != nil {
			return "", fmt.Errorf("failed to add payment: %w", err)
		}
	}

	fmt.Printf("🔧 Service: Validating totals...\n")
	totalItems, err := s.repo.GetTotalItems(ctx, checkoutID)
	if err != nil {
		return "", fmt.Errorf("failed to get total items: %w", err)
	}

	totalPayments, err := s.repo.GetTotalPayments(ctx, checkoutID)
	if err != nil {
		return "", fmt.Errorf("failed to get total payments: %w", err)
	}

	fmt.Printf("  Total items: %.2f\n", totalItems)
	fmt.Printf("  Total payments: %.2f\n", totalPayments)

	if totalItems != totalPayments {
		return "", fmt.Errorf("payment mismatch: items=%.2f, payments=%.2f", totalItems, totalPayments)
	}

	fmt.Printf("🔧 Service: Marking as paid...\n")
	if err := s.repo.MarkPaid(ctx, checkoutID); err != nil {
		return "", fmt.Errorf("failed to mark as paid: %w", err)
	}

	fmt.Printf("✅ Service: Checkout completed successfully\n")
	return checkoutID, nil
}
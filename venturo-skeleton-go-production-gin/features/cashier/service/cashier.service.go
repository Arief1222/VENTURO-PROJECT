package service

import (
	"context"
	"errors"

	"venturo-go-skeleton/features/cashier/dto"
	"venturo-go-skeleton/features/cashier/repository"
	"venturo-go-skeleton/features/checkout/model"
)

type CashierService interface {
	Pay(ctx context.Context, req dto.PayRequest) (*dto.PayResponse, error)
}

type cashierService struct {
	repo repository.CashierRepository
}

func NewCashierService(repo repository.CashierRepository) CashierService {
	return &cashierService{repo: repo}
}

func (s *cashierService) Pay(
	ctx context.Context,
	req dto.PayRequest,
) (*dto.PayResponse, error) {

	checkoutTotal, err := s.repo.GetCheckoutTotal(ctx, req.CheckoutID)
	if err != nil {
		return nil, err
	}

	paidTotal, err := s.repo.GetTotalPayments(ctx, req.CheckoutID)
	if err != nil {
		return nil, err
	}

	if paidTotal+req.Amount > checkoutTotal {
		return nil, errors.New("jumlah pembayaran melebihi total belanja")
	}

	payment := &model.CheckoutPayment{
		CheckoutID: req.CheckoutID,
		Method:     req.Method,
		Amount:     req.Amount,
	}

	if err := s.repo.AddPayment(ctx, payment); err != nil {
		return nil, err
	}

	// cek apakah sudah lunas
	if paidTotal+req.Amount == checkoutTotal {
		if err := s.repo.MarkCheckoutPaid(ctx, req.CheckoutID); err != nil {
			return nil, err
		}

		return &dto.PayResponse{
			CheckoutID: req.CheckoutID,
			Status:     "paid",
			Message:    "Pembayaran lunas",
		}, nil
	}

	return &dto.PayResponse{
		CheckoutID: req.CheckoutID,
		Status:     "partial",
		Message:    "Pembayaran sebagian berhasil",
	}, nil
}

package repository

import (
	"context"
	"database/sql"
	"errors"

	"venturo-go-skeleton/features/checkout/model"
)

type CashierRepository interface {
	GetCheckoutTotal(ctx context.Context, checkoutID string) (float64, error)
	GetTotalPayments(ctx context.Context, checkoutID string) (float64, error)
	AddPayment(ctx context.Context, p *model.CheckoutPayment) error
	MarkCheckoutPaid(ctx context.Context, checkoutID string) error
}

type mysqlRepo struct {
	db *sql.DB
}

func NewCashierRepository(db *sql.DB) CashierRepository {
	return &mysqlRepo{db: db}
}

func (r *mysqlRepo) GetCheckoutTotal(ctx context.Context, checkoutID string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx, `
		SELECT total_amount
		FROM checkout_sessions
		WHERE id = ?
	`, checkoutID).Scan(&total)

	if err == sql.ErrNoRows {
		return 0, errors.New("checkout tidak ditemukan")
	}
	return total, err
}

func (r *mysqlRepo) GetTotalPayments(ctx context.Context, checkoutID string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM checkout_payments
		WHERE checkout_id = ?
	`, checkoutID).Scan(&total)

	return total, err
}

func (r *mysqlRepo) AddPayment(ctx context.Context, p *model.CheckoutPayment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO checkout_payments (checkout_id, method, amount)
		VALUES (?, ?, ?)
	`, p.CheckoutID, p.Method, p.Amount)
	return err
}

func (r *mysqlRepo) MarkCheckoutPaid(ctx context.Context, checkoutID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE checkout_sessions
		SET status = 'paid'
		WHERE id = ?
	`, checkoutID)
	return err
}

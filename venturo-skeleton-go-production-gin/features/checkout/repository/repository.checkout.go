package repository

import (
	"context"
	"database/sql"

	"venturo-go-skeleton/features/checkout/model"
)

type CheckoutRepository interface {
	CreateSession(ctx context.Context, s *model.CheckoutSession) error
	AddItem(ctx context.Context, item *model.CheckoutItem) error
	AddPayment(ctx context.Context, payment *model.CheckoutPayment) error
	GetTotalItems(ctx context.Context, checkoutID string) (float64, error)
	GetTotalPayments(ctx context.Context, checkoutID string) (float64, error)
	MarkPaid(ctx context.Context, checkoutID string) error
	DecreaseStock(ctx context.Context, itemID int64, qty int) error
}

type mysqlRepo struct {
	db *sql.DB
}

func NewCheckoutRepository(db *sql.DB) CheckoutRepository {
	return &mysqlRepo{db: db}
}

func (r *mysqlRepo) CreateSession(ctx context.Context, s *model.CheckoutSession) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO checkout_sessions (id, user_id, payment_method, total_amount, status)
		VALUES (?, ?, ?, ?, ?)
	`, s.ID, s.UserID, s.PaymentMethod, s.TotalAmount, s.Status)
	return err
}

func (r *mysqlRepo) AddItem(ctx context.Context, item *model.CheckoutItem) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO checkout_items
		(checkout_id, item_id, item_name, price, qty, subtotal)
		VALUES (?, ?, ?, ?, ?, ?)
	`, item.CheckoutID, item.ItemID, item.ItemName, item.Price, item.Qty, item.Subtotal)
	return err
}

func (r *mysqlRepo) AddPayment(ctx context.Context, p *model.CheckoutPayment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO checkout_payments (checkout_id, method, amount)
		VALUES (?, ?, ?)
	`, p.CheckoutID, p.Method, p.Amount)
	return err
}

func (r *mysqlRepo) GetTotalItems(ctx context.Context, checkoutID string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(subtotal), 0)
		FROM checkout_items
		WHERE checkout_id = ?
	`, checkoutID).Scan(&total)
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

func (r *mysqlRepo) MarkPaid(ctx context.Context, checkoutID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE checkout_sessions
		SET status = 'paid'
		WHERE id = ?
	`, checkoutID)
	return err
}

func (r *mysqlRepo) DecreaseStock(ctx context.Context, itemID int64, qty int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE items
		SET stock = stock - ?
		WHERE id = ? AND stock >= ?
	`, qty, itemID, qty)
	return err
}

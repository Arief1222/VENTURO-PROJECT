package model

import "time"

type CheckoutSession struct {
    ID            string    `db:"id"`
    UserID        *int64    `db:"user_id"`
    PaymentMethod string    `db:"payment_method"`
    TotalAmount   float64   `db:"total_amount"`
    Status        string    `db:"status"`
    CreatedAt     time.Time `db:"created_at"`
}

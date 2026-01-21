package model

import "time"

type CheckoutPayment struct {
    ID         int64
    CheckoutID string
    Method     string // cash | qris | transfer
    Amount     float64
    Reference  *string
    CreatedAt  time.Time
}

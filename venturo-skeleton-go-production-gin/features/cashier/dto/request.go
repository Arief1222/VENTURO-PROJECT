package dto

type PayRequest struct {
	CheckoutID string  `json:"checkout_id" binding:"required"`
	Method     string  `json:"method" binding:"required"` // cash | qris | transfer
	Amount     float64 `json:"amount" binding:"required"`
}

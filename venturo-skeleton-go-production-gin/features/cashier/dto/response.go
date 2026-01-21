package dto

type PayResponse struct {
	CheckoutID string `json:"checkout_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

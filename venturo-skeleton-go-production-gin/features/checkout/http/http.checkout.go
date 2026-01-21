// features/checkout/http/http.checkout.go

package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"venturo-go-skeleton/features/checkout/model"
	"venturo-go-skeleton/features/checkout/service"
)

type Handler struct {
	svc service.CheckoutService
}

func NewHandler(svc service.CheckoutService) *Handler {
	return &Handler{svc: svc}
}

type CheckoutRequest struct {
	PaymentMethod string `json:"payment_method"`

	Items []struct {
		ItemID int64   `json:"item_id"`
		Name   string  `json:"name"`
		Price  float64 `json:"price"`
		Qty    int     `json:"qty"`
	} `json:"items"`

	Payments []struct {
		Method string  `json:"method"`
		Amount float64 `json:"amount"`
	} `json:"payments"`
}

func (h *Handler) Checkout(c *gin.Context) {
	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("❌ Bind JSON error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// ✅ Log request
	fmt.Printf("📦 Checkout Request:\n")
	fmt.Printf("  Payment Method: %s\n", req.PaymentMethod)
	fmt.Printf("  Items: %d\n", len(req.Items))
	fmt.Printf("  Payments: %d\n", len(req.Payments))

	// mapping items
	var items []service.CheckoutItemInput
	for i, it := range req.Items {
		fmt.Printf("  Item[%d]: ID=%d, Name=%s, Price=%.2f, Qty=%d\n", 
			i, it.ItemID, it.Name, it.Price, it.Qty)
		
		items = append(items, service.CheckoutItemInput{
			ItemID: it.ItemID,
			Name:   it.Name,
			Price:  it.Price,
			Qty:    it.Qty,
		})
	}

	// mapping payments
	var payments []model.CheckoutPayment
	for i, p := range req.Payments {
		fmt.Printf("  Payment[%d]: Method=%s, Amount=%.2f\n", i, p.Method, p.Amount)
		
		payments = append(payments, model.CheckoutPayment{
			Method: p.Method,
			Amount: p.Amount,
		})
	}

	fmt.Printf("🚀 Calling service.Checkout...\n")
	
	checkoutID, err := h.svc.Checkout(
		c.Request.Context(),
		nil, // userID → nanti ambil dari auth
		req.PaymentMethod,
		items,
		payments,
	)
	
	if err != nil {
		fmt.Printf("❌ Checkout service error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"message": "Failed to process checkout",
		})
		return
	}

	fmt.Printf("✅ Checkout success: %s\n", checkoutID)

	c.JSON(http.StatusOK, gin.H{
		"checkout_id": checkoutID,
		"status":      "success",
	})
}
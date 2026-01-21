package model

type CheckoutItem struct {
    ID         int64   `db:"id"`
    CheckoutID string  `db:"checkout_id"`
    ItemID     int64   `db:"item_id"`
    ItemName   string  `db:"item_name"`
    Price      float64 `db:"price"`
    Qty        int     `db:"qty"`
    Subtotal   float64 `db:"subtotal"`
}

package model

type IncomingOrder struct {
	OrderID       uint   `json:"order_id"`
	ItemName      string `json:"item_name"`
	Ammount       int    `json:"ammount"`
	PaymentStatus string `json:"payment_status"`
}

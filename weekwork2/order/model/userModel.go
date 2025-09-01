package model

import "errors"

type Order struct {
	OrderId       uint   `json:"order_id" gorm:"primaryKey;autoIncrement"`
	ItemName      string `json:"item_name"`
	Ammount       int    `json:"ammount"`
	PaymentStatus string `json:"payment_status"`
}

func (u *Order) ValidateOrder() error {
	if u.ItemName == "" {
		return errors.New("item name is empty")
	}
	if u.Ammount < 0 {
		return errors.New("ammount is less than zero")
	}
	return nil
}

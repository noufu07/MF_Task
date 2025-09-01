package model

import "errors"

type Payment struct {
	PaymentId     uint   `json:"Payment_id" gorm:"primaryKey;autoIncrement"`
	OrderId       uint   `json:"order_id"`
	Ammount       int    `json:"ammount"`
	PaymentStatus string `json:"payment_status"`
}

func (u *Payment) ValidatePayment() error {

	if u.Ammount < 0 {
		return errors.New("ammount is less than zero")
	}
	return nil
}

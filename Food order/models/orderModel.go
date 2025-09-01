package models

import "time"

type Order struct {
	OrderId      uint      `json:"order_id" gorm:"primaryKey"`
	CustomerName string    `json:"customer_name"`
	Address      string    `json:"adress"`
	Item         string    `json:"item"`
	Size         string    `json:"size"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

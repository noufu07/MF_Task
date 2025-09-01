package models

import (
	"time"

	"gorm.io/datatypes"
)

type OrderEvent struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID   uint           `json:"order_id"`
	Event     string         `json:"event"`
	Timestamp time.Time      `json:"timestamp"`
	Meta      datatypes.JSON `json:"meta,omitempty"` // Use this for JSON fields
}

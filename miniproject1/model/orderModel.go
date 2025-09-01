package model

import (
	"errors"
	"time"
)

type Order struct {
	Id          int        `json:"id"`
	UserId      string     `json:"user_id"`
	SchemeCode  string     `json:"scheme_code"`
	Side        string     `json:"side"` // BUY or SELL
	Amount      float64    `json:"amount"`
	Status      string     `json:"status"` // PLACED or CONFIRMED
	NavUsed     float64    `json:"nav_used"`
	Units       float64    `json:"units"`
	ContractUrl string     `json:"contract_url,omitempty"`
	PlacedAt    time.Time  `json:"placed_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

func (u Order) ToBytes() {
	panic("unimplemented")
}

func (u *Order) ValidateOrder() error {
	if u.SchemeCode == "" {
		return errors.New("item name is empty")
	}
	if u.Amount < 0 {
		return errors.New("ammount is less than zero")
	}
	return nil
}

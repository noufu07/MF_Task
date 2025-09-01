package main

import "fmt"

type Order interface {
	Execute() error
}

type BaseOrder struct {
	Quantity int
	Symbol   string
}
type MarketOrder struct {
	BaseOrder
}

type LimitOrder struct {
	BaseOrder
	LimitPrice  float64
	MarketPrice float64
}

func (m MarketOrder) Execute() error {
	fmt.Printf("Processing Market Order: Buying %d %s at Market Price\n", m.Quantity, m.Symbol)
	return nil
}

func (l LimitOrder) Execute() error {
	if l.LimitPrice < l.MarketPrice {
		return fmt.Errorf("Limit Order Failed: Limit price ₹%.2f is below market price ₹%.2f", l.LimitPrice, l.MarketPrice)
	}
	fmt.Printf("Processing Limit Order: Buying %d %s at ₹%.2f\n", l.Quantity, l.Symbol, l.LimitPrice)
	return nil

}

func ProcessOrder(o Order) {
	err := o.Execute()
	if err != nil {
		fmt.Println("Error:", err)
	}
}

func main() {
	l1 := MarketOrder{BaseOrder{Quantity: 10, Symbol: "INF"}}
	ProcessOrder(l1)

	l2 := LimitOrder{BaseOrder: BaseOrder{Quantity: 13, Symbol: "TATA"}, LimitPrice: 200, MarketPrice: 100}
	ProcessOrder(l2)

	l3 := LimitOrder{BaseOrder: BaseOrder{Quantity: 13, Symbol: "TATA"}, LimitPrice: 100, MarketPrice: 200}
	ProcessOrder(l3)
}

// 🧩 Assignment 3: Order Executor with Interfaces
// Concepts to Use:
// Interfaces
// Struct embedding
// Error handling
// Dependency injection

// Problem Statement:
// Design an order executor system where different order types (MarketOrder, LimitOrder) implement a common interface Order.
// Interface:
// go
// CopyEdit
// type Order interface {
//    Execute() error
// }

// Requirements:
// Create 2 types: MarketOrder, LimitOrder
// Each must have an Execute() method
// Implement a ProcessOrder(Order) function to call the interface

// Sample Output:
// go
// CopyEdit
// Processing Market Order: Buying 50 INFY at Market Price
// Processing Limit Order: Buying 100 AAPL at ₹174.25

// Extension:
// Add error simulation (e.g., if limit price is below market)
// Use fmt.Errorf for rich error reporting

package main

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=trade password=trade123 dbname=tradedb port=5433 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("connection is failed")
	} else {
		fmt.Println("done conection")
	}
	err = db.AutoMigrate(&Trade{})
	if err != nil {
		fmt.Println("AutoMigrate failed:", err)
		return
	}
	for {
		fmt.Println("-----------------------------------------------")
		fmt.Println("Enter the choice")
		fmt.Println("1. Place order")
		fmt.Println("2. Get position")
		var operation uint8
		fmt.Scanln(&operation)

		switch operation {
		case 1:
			time := time.Now()

			var symbol string
			var tradetype string
			var quantity int
			var amount int

			fmt.Println("Enter symbol, trade type (Buy/Sell), quantity, and price (e.g., INF Buy 100 1200):")
			fmt.Scanln(&symbol, &tradetype, &quantity, &amount)

			p1 := AddTrade(symbol, tradetype, quantity, quantity*amount, time)
			result := db.Create(p1) // inserts the record into DB
			if result.Error != nil {
				fmt.Println("Error creating trade:", result.Error)
			} else {
				fmt.Println("Order placed")
			}

		case 2:
			GetNetPosition(db)

		}
	}
}

func AddTrade(symbol string, tradetype string, quantity int, ammount int, time time.Time) *Trade {
	return &Trade{Symbol: symbol, Tradetype: tradetype, Quantity: quantity, Ammount: ammount, Time: time}
}
func GetNetPosition(db *gorm.DB) {
	fmt.Println("selected net")
	var trade []Trade
	db.Find(&trade)
	// fmt.Println(trade)
	// netShares := 0
	// netPrice := 0
	netShares := make(map[string]int)

	netInvestment := make(map[string]int)

	for _, v := range trade {
		symbol := v.Symbol
		if v.Tradetype == "Buy" {
			netInvestment[symbol] = netInvestment[symbol] + v.Ammount
			netShares[symbol] = netShares[symbol] + v.Quantity
			// fmt.Println(symbol, netShares[symbol], netInvestment[symbol])
		} else if v.Tradetype == "Sell" {
			netInvestment[symbol] = netInvestment[symbol] - v.Ammount
			netShares[symbol] = netShares[symbol] - v.Quantity

		}
	}
	// fmt.Println("Netwshare", netShares)
	// fmt.Println("Invstment", netInvestment)

	for k, _ := range netInvestment {
		fmt.Println(k, ": Net share", netShares[k], "Net investment", netInvestment[k])
	}
	// fmt.Println("INFY:", netShares, "shares, Net Investment:")
}

type Trade struct {
	Symbol    string
	Tradetype string
	Quantity  int
	Ammount   int
	Time      time.Time
}

// Assignment 2: Portfolio Tracker Using GORM
// Concepts to Use:
// gorm ORM for PostgreSQL
// Structs and methods
// Error handling
// Basic CRUD

// Problem Statement:
// Implement a simple portfolio tracking system that stores buy/sell trades in a PostgreSQL DB using GORM.

// Features:
// Create a Trade struct
// Store trades into DB
// Provide a function GetNetPosition() that calculates holdings per symbol

// Sample Input:
// go
// CopyEdit
// // Buy 100 INFY at ₹1400
// AddTrade("INFY", "BUY", 100, 1400)
// // Sell 40 INFY at ₹1410
// AddTrade("INFY", "SELL", 40, 1410)
// Sample Output of GetNetPosition():
// go
// CopyEdit
// INFY: 60 shares, Net Investment: ₹84,000
// Constraints:
// Use GORM models and migration
// Should include basic error handling
// Store trade timestamp

// import (
//   "gorm.io/driver/postgres"
//   "gorm.io/gorm"
// )

// dsn := "host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
// db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

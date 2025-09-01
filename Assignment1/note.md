package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	tickers := []string{"AAPL", "GOOG", "INFY"}
	ch := make(chan string)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Start a goroutine for each ticker
	for _, ticker := range tickers {
		go func(ticker string) {
			price := 100.0 + rand.Float64()*50
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(1 * time.Second):
					// Simulate price change
					price += rand.Float64()*2 - 1 // +/- 1
					t := time.Now().Format("15:04:05")
					ch <- fmt.Sprintf("[%s] %s: %.2f", t, ticker, price)
				}
			}
		}(ticker)
	}

	// Receive and print updates
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Done.")
			return
		case msg := <-ch:
			fmt.Println(msg)
		}
	}
}

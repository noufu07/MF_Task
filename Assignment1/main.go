package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var wg *sync.WaitGroup

type tickerData struct {
	tickerName string
	price      int
	time       string
}

func main() {
	ch := make(chan *tickerData)
	done := make(chan struct{})
	wg = new(sync.WaitGroup)

	tickers := []string{"AAPL", "GOOG", "INFY"}
	// fmt.Println(tickers)

	for _, ticker := range tickers {
		wg.Add(1)
		go func(ticker string) {
			defer wg.Done()

			for {
				select {
				case <-done:
					return

				default:
					time.Sleep(1 * time.Second)
					now := time.Now()
					formattedTime := now.Format("2006-01-02 03:04:05 PM")

					randomInt := rand.Intn(100000)
					p1 := New(ticker, randomInt, formattedTime)
					ch <- p1
				}
			}

		}(ticker)
	}

	go func() {
		for data := range ch {
			fmt.Printf("[%s] %s: %d\n", data.time, data.tickerName, data.price)
		}
	}()
	time.Sleep(10 * time.Second)
	close(done)
	// time.Sleep(time.Millisecond * 10)
	wg.Wait()
	close(ch)

}

func New(ticker string, price int, time string) *tickerData {
	return &tickerData{tickerName: ticker, price: price, time: time}
}

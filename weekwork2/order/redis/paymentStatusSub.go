package redisHandler

import (
	"context"
	"encoding/json"
	"fmt"
	"weekwork2/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func ListenPaymentStatus(ctx context.Context, rdb *redis.Client, db *gorm.DB) {
	pubsub := rdb.Subscribe(ctx, "payment-status") // Subscribe to "mychannel"
	ch := pubsub.Channel()

	fmt.Println("Subscribed to payment-status channel. Waiting for messages...")
	go func() {

		for msg := range ch {
			go func(payload string) {
				var result struct {
					OrderID uint   `json:"order_id"`
					Status  string `json:"status"`
				}

				fmt.Println("Received:", payload)
				err := json.Unmarshal([]byte(payload), &result)
				if err != nil {
					fmt.Println("Failed to parse order:", err)
				} else {
					fmt.Println("parsed")
					fmt.Println(result)

				}

				db.Model(&model.Order{}).Where("order_id = ?", result.OrderID).Update("payment_status", result.Status)

			}(msg.Payload)
		}

	}()
}

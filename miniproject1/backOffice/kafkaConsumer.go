package backoffice

import (
	"context"
	"encoding/json"
	"fmt"
	"mutualfund/model"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm"
)

func Consumer(db *gorm.DB) {
	// Connect to Kafka (no consumer group)
	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:19092"),
		kgo.ConsumeTopics("orders.placed"),
	)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	ctx := context.Background()
	fmt.Println("Simple Kafka consumer started...")

	for {
		fetches := client.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			fmt.Println("Fetch errors:", errs)
		}

		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()
			time.Sleep(3 * time.Second)

			// Decode JSON to Order struct
			var order model.Order
			if err := json.Unmarshal(record.Value, &order); err != nil {
				fmt.Println("Failed to decode order:", err)
				continue
			}

			// Backoffice operation
			fmt.Printf("Processing order %d: scheme=%s, amount=%f, side=%s\n",
				order.Id, order.SchemeCode, order.Amount, order.Side)

			order.Units = order.Amount / order.NavUsed
			order.Status = "Approved"
			confirmedAt := time.Now()
			// Update DB
			if err := db.Model(&model.Order{}).Where("id = ?", order.Id).Updates(map[string]interface{}{
				"units": order.Units, "status": order.Status, "confirmed_at": &confirmedAt,
			}).Error; err != nil {
				fmt.Println("Failed to update order in DB:", err)
			} else {
				fmt.Println("Order updated in DB successfully")
			}
		}
	}
}

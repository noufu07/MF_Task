package database

import (
	"context"
	"encoding/json"
	"fmt"
	"mutualfund/model"

	"github.com/twmb/franz-go/pkg/kgo"
)

var KafkaClient *kgo.Client
var ctx = context.Background()

func InitKafka(brokers []string, topic string) {
	var err error
	KafkaClient, err = kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.DefaultProduceTopic(topic),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		fmt.Println("Failed to create Kafka client: %v", err)

	}
	fmt.Println("Kafka client initialized for topic:", topic)
}

func PublishOrder(order model.Order) {
	if KafkaClient == nil {
		fmt.Println("Kafka client not initialized")
		return
	}
	value, err := json.Marshal(order)
	if err != nil {
		fmt.Println("Failed to marshal order:", err)
		return
	}

	record := &kgo.Record{
		Topic: "orders.placed",
		Key:   nil,
		Value: value, // convert struct to bytes
	}

	KafkaClient.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			fmt.Println("Failed to produce:", err)
		} else {
			fmt.Printf("Produced order %s to partition %d, offset %d\n",
				order.UserId, r.Partition, r.Offset)

		}
	})
}

func CloseKafka() {
	if KafkaClient != nil {
		KafkaClient.Flush(ctx)
		KafkaClient.Close()
		fmt.Println("Kafka client closed")
	}
}

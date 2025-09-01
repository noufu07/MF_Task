package redisHandler

import (
	"context"
	"encoding/json"
	"fmt"
	"weekwork2/model"

	"github.com/redis/go-redis/v9"
)

func OrderChannelPubFunc(order *model.Order, ctx context.Context, rdb *redis.Client) {
	data, _ := json.Marshal(order)
	err := rdb.Publish(ctx, "order-channel", data).Err()
	if err != nil {
		panic(err)
	}

	fmt.Println("Published from Order service:", order)
}

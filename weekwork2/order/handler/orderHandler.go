package handler

import (
	"context"
	"fmt"
	"weekwork2/model"
	redisHandler "weekwork2/redis"

	// "weekwork2/redisHandler"

	"github.com/redis/go-redis/v9"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var ctx = context.Background()

var rdb = redis.NewClient(&redis.Options{
	Addr: "redis-server:6379",
})

func PlaceOrder(db *gorm.DB) fiber.Handler {

	return func(c *fiber.Ctx) error {

		order := new(model.Order)
		err := c.BodyParser(order)
		if err != nil {
			return err
		}
		err = order.ValidateOrder()
		if err != nil {
			fmt.Println(err)
			return c.SendString(err.Error())

		}

		tx := db.Create(order)
		if tx.Error != nil {
			fmt.Println("Iam tx", tx.Error)
		} else {

			// data, _ := json.Marshal(order)
			// err = rdb.Publish(ctx, "order-channel", data).Err()
			// if err != nil {
			// 	panic(err)
			// }

			// fmt.Println("Published from Order service:", order)
			redisHandler.OrderChannelPubFunc(order, ctx, rdb)
		}

		return c.JSON(order)
	}

}

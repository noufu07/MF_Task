// Two applications
// Users and Orders
// Payments
// When the user makes the order --> It should go to a channel(redis) or topic (kafka)

// The payment consumer should read the order and then generate some random number and
// if even make the payment successful so that it should also update the orders table ,
// if the payment if failure it should update the order table as failure

// There are two databases.. 1. user and orders 2. payments (payment id, order id , amount, status)
// and two channels(redis) or topics(kafka) that should talk to each other in the producer , consumer
//  way and ensure that the both tables in both the databases should be update..

package main

import (
	"context"
	"fmt"
	"weekwork2/database"
	"weekwork2/handler"
	redisHandler "weekwork2/redis"

	"weekwork2/model"
	// "weekwork2/redisHandler"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func main() {

	// ------------Redis-----------------------------------------------------
	var ctx = context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis-server:6379",
	})
	// ------------Redis-----------------------------------------------------

	app := fiber.New()

	// DSN := "host=pg user=app password=app123 dbname=usersdb port=5432"
	DSN := "host=db-service user=app password=app123 dbname=usersdb port=5432 sslmode=disable"

	db, err := database.GetConnection(DSN)
	if err != nil {
		fmt.Println("Database connection failed", err)
	} else {
		fmt.Println("Database connection sucess")
	}
	InitDb(db)
	// p1 := model.Order{ItemName: "mobile", Ammount: 100, PaymentStatus: "pending"}
	// err = p1.ValidateOrder()
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println(p1)
	// }
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("Ok")
	})
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to GO payment demo")
	})

	app.Post("/Order", handler.PlaceOrder(db))
	// ------------------------REDIS-------------------------------------

	// pubsub := rdb.Subscribe(ctx, "payment-status") // Subscribe to "mychannel"
	// ch := pubsub.Channel()

	// fmt.Println("Subscribed to payment-status channel. Waiting for messages...")
	// go func() {

	// 	for msg := range ch {
	// 		go func(payload string) {
	// 			var result struct {
	// 				OrderID uint   `json:"order_id"`
	// 				Status  string `json:"status"`
	// 			}

	// 			fmt.Println("Received:", payload)
	// 			err = json.Unmarshal([]byte(payload), &result)
	// 			if err != nil {
	// 				fmt.Println("Failed to parse order:", err)
	// 			} else {
	// 				fmt.Println("parsed")
	// 				fmt.Println(result)

	// 			}

	// 			db.Model(&model.Order{}).Where("order_id = ?", result.OrderID).Update("payment_status", result.Status)

	// 		}(msg.Payload)
	// 	}

	// }()
	redisHandler.ListenPaymentStatus(ctx, rdb, db)
	app.Listen(":3000")
}

func InitDb(db *gorm.DB) {
	db.AutoMigrate(&model.Order{})
}

// func PlaceOrder(db *gorm.DB) fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		order := new(model.Order)
// 		err := c.BodyParser(order)
// 		if err != nil {
// 			return err
// 		}
// 		err = order.ValidateOrder()
// 		if err != nil {
// 			fmt.Println(err)
// 			return c.SendString(err.Error())

// 		}
// 		tx := db.Create(order)
// 		if tx.Error != nil {
// 			fmt.Println("Iam tx", tx.Error)
// 		}

// 		return c.JSON(order)
// 	}

// }

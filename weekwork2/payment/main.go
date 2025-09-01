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
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
	"weekwork2/database"

	// "weekwork2/handler"
	"weekwork2/model"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func main() {
	var ctx = context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis-server:6379",
	})

	// ------------------------------------------------------------------
	app := fiber.New()

	DSN := "host=pgpayment user=pgpayment password=pgpayment123 dbname=paymentsdb port=5432"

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
		return c.SendString("Welcome to GO payment ")
	})

	// app.Post("/Payment", handler.PlaceOrder(db))

	// ------------------------REDIS-------------------------------------

	pubsub := rdb.Subscribe(ctx, "order-channel")
	ch := pubsub.Channel()

	fmt.Println("Subscribed to order-channel. Waiting for messages...")
	go func() {

		for msg := range ch {
			go func(payload string) {
				order := new(model.IncomingOrder)
				fmt.Println("Received:", payload)
				err = json.Unmarshal([]byte(payload), &order)
				if err != nil {
					fmt.Println("Failed to parse order:", err)
				} else {
					fmt.Println("parsed")
					fmt.Println(order)

				}

				payment := model.Payment{OrderId: order.OrderID, Ammount: order.Ammount, PaymentStatus: order.PaymentStatus}
				fmt.Println(payment)
				tx := db.Create(&payment)
				if tx.Error != nil {
					fmt.Println("error while inserting to payment db", tx)
				}
				rand.Seed(time.Now().UnixNano())
				status := "Failure"
				if rand.Intn(2) == 0 {
					status = "Success"
				}
				time.Sleep(time.Second * 8)
				db.Model(&payment).Where("order_id = ?", order.OrderID).Update("payment_status", status)

				result := map[string]interface{}{
					"order_id": order.OrderID,
					"status":   status,
				}
				resultJSON, err := json.Marshal(result)
				if err == nil {
					rdb.Publish(ctx, "payment-status", resultJSON)
				} else {
					fmt.Println("Failed to marshal payment status:", err)
				}
			}(msg.Payload)
		}

	}()

	app.Listen(":5000")
}

func InitDb(db *gorm.DB) {
	db.AutoMigrate(&model.Payment{})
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

package handler

import (
	"fmt"
	"mutualfund/database"
	"mutualfund/model"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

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
		order.Status = "Placed"
		order.PlacedAt = time.Now().Local()
		navStr, err := database.Rdb.Get(database.Ctx, order.SchemeCode).Result()
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "NAV not found for scheme " + order.SchemeCode,
			})
		}
		// Extract JWT from context
		user := c.Locals("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		userID := claims["sub"].(string) // adjust if needed
		order.UserId = userID

		// Extract NAV
		nav, convErr := strconv.ParseFloat(navStr, 64)
		if convErr != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Invalid NAV format in Redis",
			})
		}
		order.NavUsed = nav // save NAV in order object
		tx := db.Create(order)
		if tx.Error != nil {
			fmt.Println("Iam tx", tx.Error)
		} else {
			database.PublishOrder(*order)

			// redisHandler.OrderChannelPubFunc(order, ctx, rdb)
		}

		return c.JSON(order)
	}
}

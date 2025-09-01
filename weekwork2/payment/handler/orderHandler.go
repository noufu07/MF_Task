// package handler

// import (
// 	"fmt"
// 	"weekwork2/model"

// 	"github.com/gofiber/fiber/v2"
// 	"gorm.io/gorm"
// )

// func PlaceOrder(db *gorm.DB) fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		order := new(model.Payment)
// 		err := c.BodyParser(order)
// 		if err != nil {
// 			return err
// 		}
// 		err = order.ValidatePayment()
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
package handler

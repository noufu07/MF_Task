package main

import (
	"demo/database"
	"demo/models"

	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func main() {

	dsn := `host=localhost user=app password=app123 dbname=usersdb port=5432 sslmode=disable`
	db, err := database.GetConnection(dsn)
	if err != nil {
		fmt.Println("Database connection failed")

	} else {
		fmt.Println("Database connection done")

	}
	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("Ok")

	})
	app.Post("/order", func(c *fiber.Ctx) error {
		order := new(models.Order)
		err := c.BodyParser(&order)
		if err != nil {
			return c.SendString("Order failed")
		}
		go UpdateStatus(order.OrderId, order, db)
		db.Create(order)
		return c.JSON(order)
	})
	app.Get("/getall", func(c *fiber.Ctx) error {
		order := new([]models.Order)
		result := db.Find(&order)
		fmt.Println(result)
		if result.Error != nil {
			return c.SendString("Failed fetch all orders")
		}

		return c.JSON(order)
	})

	app.Get("/:id", func(c *fiber.Ctx) error {
		order := new([]models.Order)
		var events []models.OrderEvent
		id := c.Params("id")

		if err := db.Where("order_id = ?", id).First(&order).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Order not found"})
		}

		if err := db.Where("order_id = ?", id).Find(&events).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch events"})
		}

		// Compose response
		response := fiber.Map{
			"order":  order,
			"events": events,
		}

		return c.JSON(response)

	})

	Init(db)
	app.Listen(":5000")

}

func UpdateStatus(OrderId uint, order *models.Order, db *gorm.DB) {

	statuses := []string{"PREPARING", "COOKING", "OUT_FOR_DELIVERY", "DELIVERED"}
	for _, status := range statuses {
		time.Sleep(5 * time.Second)
		db.Model(&models.Order{}).Where("order_id = ?", OrderId).Update("status", status)
		event := models.OrderEvent{
			OrderID: OrderId,

			Event: status,
		}
		db.Create(&event)
	}
}

func Init(db *gorm.DB) {
	db.AutoMigrate(&models.Order{}, &models.OrderEvent{})
}

package main

import (
	"fmt"
	"math/rand"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=order password=order123 dbname=orderdb port=5434 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("connection is failed")
	} else {
		fmt.Println("done conection")
	}
	err = db.AutoMigrate(&User{})
	if err != nil {
		fmt.Println("AutoMigrate failSSSed:", err)
		return
	}
	err = db.AutoMigrate(&Order{})
	if err != nil {
		fmt.Println("AutoMigrate failed:", err)
		return
	}

	// p1 := NewUser("Nowfal1", "nowfal@omenest1.com")
	// result := db.Create(p1) // inserts the record into DB
	// if result.Error != nil {
	// 	fmt.Println("Error creating trade:", result.Error)
	// } else {
	// 	fmt.Println("Order placed")
	// }
	// // fmt.Println(*p1)
	// o1 := NewOrder(p1.ID, "Pending1", 1000)
	// result1 := db.Create(o1) // inserts the record into DB
	// if result1.Error != nil {
	// 	fmt.Println("Error creating trade:", result.Error)
	// } else {
	// 	fmt.Println("Order placed")
	// }
	// fmt.Println(o1)

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	app.Post("/user", func(c *fiber.Ctx) error {
		user := new(User)
		c.BodyParser(&user)

		db.Create(user)

		return c.JSON(user)
	})

	app.Listen(":4000")
}

type User struct {
	ID    uint8   `json:"id" gorm:"primaryKey"`
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Order []Order `json:"order" gorm:"foreignKey:user_id"`
}

type Order struct {
	ID         uint8  `json:"id" gorm:"primaryKey"`
	UserId     uint8  `json:"user_id"`
	Status     string `json:"status"`
	TotalCents int    `json:"total_cents"`
	// Time       time.Time `json:"time"`
}

func NewUser(name string, email string) *User {
	id := rand.Intn(100)
	return &User{ID: uint8(id), Name: name, Email: email}
}

func NewOrder(userid uint8, status string, total_cents int) *Order {
	id := rand.Intn(100)
	return &Order{ID: uint8(id), UserId: userid, Status: status, TotalCents: total_cents}
}

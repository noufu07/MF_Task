package main

import (
	"fmt"
	"log"
	backoffice "mutualfund/backOffice"
	"mutualfund/database"
	"mutualfund/handler"
	"mutualfund/model"
	"net/http"
	"time"

	"github.com/MicahParks/keyfunc"
	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

func main() {
	app := fiber.New()

	DSN := "host=localhost user=mfuser password=mfuser123 dbname=mutualfund_db port=5432"

	db, err := database.GetConnection(DSN)
	if err != nil {
		fmt.Println("Database connection failed", err)
	} else {
		fmt.Println("Database connection sucess")
	}
	InitDb(db)
	database.InitRedis()
	database.InitKafka([]string{"localhost:19092"}, "orders.placed")
	defer database.CloseKafka()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("Ok")
	})
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to GO payment demo")
	})

	jwksURL := "http://localhost:9090/realms/mutual-fund/protocol/openid-connect/certs"
	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{
		RefreshInterval: time.Hour,
		Client:          http.DefaultClient,
	})
	if err != nil {
		log.Fatalf("Failed to get JWKS from Keycloak: %v", err)
	}

	// JWT Middleware
	app.Use("/Order", jwtware.New(jwtware.Config{
		SigningMethod: "RS256",
		KeyFunc: func(token *jwt.Token) (interface{}, error) {
			return jwks.Keyfunc(token)
		},
	}))
	app.Post("/Order", handler.PlaceOrder(db))
	// 	app.Post("/Order", jwtware.New(jwtware.Config{

	// 		SigningKey: []byte("MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAvE0pHSsGKQMndal8YWm9U3XM2QOCAkJ8UrNsHiTtzeyQr+pLE23kIU4KZ/QH5D3sQ9YM7D5re592k8LEtQP7HSbY9D45slj3wfF0y7mxisQK2SrlG88uxFyJqhtHAidLvXNA9dlSDThNNBDmrXLPJBhrn60WDaicYqnAPXNPrJ5VKZCBttUp0YqI6e5Z990wkJ87wEpw0gwSP2QrMwk6knxMf64fhUGsJgQ44q3tUYm8d6icyl8mT3z/LIuT7tdUJXFzXnfo8MsixIq7gXlVQC0vNMCom9SIx5Z9wcqUQtC7m+awOt4mnYxUXOKwjIfOVyqNGF4bFOiuZGPjReMZkwIDAQAB"),
	// 	}), handler.PlaceOrder(db))
	go backoffice.Consumer(db)

	app.Listen(":5173")
}

func InitDb(db *gorm.DB) {
	db.AutoMigrate(&model.Order{})
	fmt.Println("Table created")
}

package main

import (
	"log"
	"os"

	"first-project/internal/handlers"
	"first-project/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Carrega .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar o .env")
	}

	// Monta DSN
	dsn := os.Getenv("DB_USER") + ":" +
		os.Getenv("DB_PASSWORD") + "@tcp(" +
		os.Getenv("DB_HOST") + ":" +
		os.Getenv("DB_PORT") + ")/" +
		os.Getenv("DB_NAME") + "?charset=utf8mb4&parseTime=True&loc=Local"

	// Conecta
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar no banco")
	}

	// Migration
	db.AutoMigrate(&models.Book{})

	app := fiber.New()

	app.Post("/books", handlers.CreateBook(db))

	app.Get("/books", func(c *fiber.Ctx) error {
		var books []models.Book
		db.Find(&books)
		return c.JSON(books)
	})

	app.Put("/books/:id", handlers.UpdateBook(db))
	app.Delete("/books/:id", handlers.DeleteBook(db))

	app.Listen(":3000")
}

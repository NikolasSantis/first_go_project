package handlers

import (
	"first-project/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreateBook(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		book := new(models.Book)

		// Faz o "bind" do JSON que vem do Vue.js para a struct
		if err := c.BodyParser(book); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Dados inválidos"})
		}

		db.Create(&book)
		return c.Status(201).JSON(book)
	}
}

func UpdateBook(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		var book models.Book

		// Verifica se existe
		if err := db.First(&book, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "Livro não encontrado",
			})
		}

		// Pega dados do body
		if err := c.BodyParser(&book); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Erro ao ler dados",
			})
		}

		db.Save(&book)

		return c.JSON(book)
	}
}

func DeleteBook(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		var book models.Book

		// Verifica se existe
		if err := db.First(&book, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "Livro não encontrado",
			})
		}

		db.Delete(&book)

		return c.JSON(fiber.Map{
			"message": "Livro deletado com sucesso",
		})
	}
}

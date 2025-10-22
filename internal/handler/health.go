package handler

import (
	"evaluator/internal/dto"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Health(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(dto.HealthResponse{
			Status:    "ok",
			Timestamp: time.Now().Format(time.RFC3339),
		})
	})
}

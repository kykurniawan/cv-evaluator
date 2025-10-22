package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

type healthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

func Health(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(healthResponse{
			Status:    "ok",
			Timestamp: time.Now().Format(time.RFC3339),
		})
	})
}

package application

import (
	"evaluator/internal/config"
	"evaluator/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type Application struct{}

func New(envFile string) (*Application, error) {
	config.Load(envFile)

	return &Application{}, nil
}

func (app *Application) RunServer() error {
	fiberApp := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
		ErrorHandler:      handler.ErrorHandler,
	})

	fiberApp.Use(recover.New())

	handler.NewCandidateHandler(fiberApp)

	return fiberApp.Listen(":" + config.Server().Port())
}

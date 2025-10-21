package application

import (
	"evaluator/internal/config"
	"evaluator/internal/database"
	"evaluator/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

type Application struct {
	db *gorm.DB
}

func New(envFile string) (*Application, error) {
	config.Load(envFile)

	db, err := database.CreateConnection()
	if err != nil {
		return nil, err
	}

	return &Application{
		db: db,
	}, nil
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

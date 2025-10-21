package application

import (
	"evaluator/internal/config"
	"evaluator/internal/handler"
	"evaluator/internal/infrastructure/database"
	"evaluator/internal/infrastructure/llm"
	"evaluator/internal/infrastructure/pdf"
	"evaluator/internal/infrastructure/storage"
	"evaluator/internal/repository"
	"evaluator/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

type Application struct {
	db             *gorm.DB
	storageService storage.Service
	llmService     llm.Service
	pdfService     pdf.Service

	fileRepository repository.File
	jobRepository  repository.Job

	candidateService service.Candidate
}

func New(envFile string) (*Application, error) {
	config.Load(envFile)

	app := &Application{}
	err := app.initializeInfrastructure()
	if err != nil {
		return nil, err
	}
	app.initializeRepositories()
	app.initializeServices()

	return app, nil
}

func (app *Application) RunServer() error {
	fiberApp := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
		ErrorHandler:      handler.Error,
	})

	app.registerHttpHandlers(fiberApp)

	fiberApp.Use(recover.New())

	return fiberApp.Listen(":" + config.Server().Port())
}

func (app *Application) initializeInfrastructure() error {
	db, err := database.CreateConnection()
	if err != nil {
		return err
	}

	storageService, err := storage.NewLocalStorageService("storage")
	if err != nil {
		return err
	}

	llmService, err := llm.NewGeminiService(config.LLM().GeminiAPIKey(), config.LLM().GeminiModel())
	if err != nil {
		return err
	}

	pdfService := pdf.NewPDFService()

	app.db = db
	app.storageService = storageService
	app.llmService = llmService
	app.pdfService = pdfService

	return nil
}

func (app *Application) initializeRepositories() {
	app.fileRepository = repository.NewFileRepository(app.db)
	app.jobRepository = repository.NewJobRepository(app.db)
}

func (app *Application) initializeServices() {
	app.candidateService = service.NewCandidateService(app.fileRepository, app.jobRepository, app.storageService, app.llmService, app.pdfService)
}

func (app *Application) registerHttpHandlers(fiberApp *fiber.App) {
	handler.Candidate(fiberApp, app.candidateService)
}

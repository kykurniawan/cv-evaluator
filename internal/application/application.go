package application

import (
	"context"
	"evaluator/internal/config"
	"evaluator/internal/handler"
	"evaluator/internal/infrastructure/database"
	"evaluator/internal/infrastructure/embedding"
	"evaluator/internal/infrastructure/llm"
	"evaluator/internal/infrastructure/pdf"
	"evaluator/internal/infrastructure/storage"
	"evaluator/internal/infrastructure/vectorstore"
	"evaluator/internal/repository"
	"evaluator/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Application struct {
	db               *gorm.DB
	storageService   storage.Service
	llmService       llm.Service
	pdfService       pdf.Service
	embeddingService embedding.Service
	vectorStore      vectorstore.Service
	ragService       service.RAG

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

	fiberApp.Use(recover.New())

	if config.Server().AuthUser() != "" && config.Server().AuthPassword() != "" {
		fiberApp.Use(basicauth.New(basicauth.Config{
			Users: map[string]string{
				config.Server().AuthUser(): config.Server().AuthPassword(),
			},
		}))
	}

	app.registerHttpHandlers(fiberApp)

	return fiberApp.Listen(":" + config.Server().Port())
}

func (app *Application) initializeInfrastructure() error {
	db, err := database.CreateConnection(config.Database().DSN())
	if err != nil {
		return err
	}

	storageService, err := storage.NewLocalStorageService(config.Storage().LocalStorageBaseDir())
	if err != nil {
		return err
	}

	llmService, err := llm.NewGeminiService(config.LLM().GeminiAPIKey(), config.LLM().GeminiModel())
	if err != nil {
		return err
	}

	embeddingService, err := embedding.NewGeminiEmbeddingService(config.LLM().GeminiAPIKey())
	if err != nil {
		return err
	}

	vectorStore, err := vectorstore.NewQdrantService(
		config.Vectorstore().QdrantHost(),
		config.Vectorstore().QdrantPort(),
		config.Vectorstore().CollectionName(),
	)
	if err != nil {
		return err
	}

	pdfService := pdf.NewPDFService()

	app.db = db
	app.storageService = storageService
	app.llmService = llmService
	app.pdfService = pdfService
	app.embeddingService = embeddingService
	app.vectorStore = vectorStore

	return nil
}

func (app *Application) initializeRepositories() {
	app.fileRepository = repository.NewFileRepository(app.db)
	app.jobRepository = repository.NewJobRepository(app.db)
}

func (app *Application) initializeServices() {
	app.ragService = service.NewRAGService(app.embeddingService, app.vectorStore, app.pdfService, "ground_truth")
	app.candidateService = service.NewCandidateService(app.fileRepository, app.jobRepository, app.storageService, app.llmService, app.pdfService, app.ragService)

	ctx := context.Background()
	err := app.ragService.InitializeGroundTruth(ctx)
	if err != nil {
		logrus.WithError(err).Warn("failed to initialize ground truth, RAG features may not work properly")
	}
}

func (app *Application) registerHttpHandlers(fiberApp *fiber.App) {
	handler.Health(fiberApp)
	handler.Candidate(fiberApp, app.candidateService)
}

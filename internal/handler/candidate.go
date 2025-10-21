package handler

import (
	"evaluator/internal/service"

	"github.com/gofiber/fiber/v2"
)

type candidate struct {
	candidateService service.Candidate
}

func Candidate(router fiber.Router, candidateService service.Candidate) {
	handler := &candidate{
		candidateService: candidateService,
	}

	routerGroup := router.Group("api/v1/candidate")
	routerGroup.Post("upload", handler.upload)
	routerGroup.Post("evaluate", handler.evaluate)
	routerGroup.Get("result", handler.result)
}

func (h *candidate) upload(ctx *fiber.Ctx) error {
	return nil
}

func (h *candidate) result(ctx *fiber.Ctx) error {
	return nil
}

func (h *candidate) evaluate(ctx *fiber.Ctx) error {
	return nil
}

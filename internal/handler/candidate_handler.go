package handler

import "github.com/gofiber/fiber/v2"

type candidateHandler struct{}

func NewCandidateHandler(router fiber.Router) {
	routerGroup := router.Group("api/v1/candidate")
	handler := &candidateHandler{}

	routerGroup.Post("upload", handler.upload)
	routerGroup.Post("evaluate", handler.evaluate)
	routerGroup.Get("result", handler.result)
}

func (h *candidateHandler) upload(ctx *fiber.Ctx) error {
	return nil
}

func (h *candidateHandler) result(ctx *fiber.Ctx) error {
	return nil
}

func (h *candidateHandler) evaluate(ctx *fiber.Ctx) error {
	return nil
}

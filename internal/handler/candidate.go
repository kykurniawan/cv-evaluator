package handler

import (
	"evaluator/internal/dto"
	"evaluator/internal/service"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const (
	MaxFileSize        = 3 * 1024 * 1024
	AllowedContentType = "application/pdf"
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
	routerGroup.Get("result/:id", handler.result)
}

func validatePDFFile(fileHeader *multipart.FileHeader) error {
	if fileHeader.Size > MaxFileSize {
		return fmt.Errorf("file size exceeds 3MB limit")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".pdf" {
		return fmt.Errorf("file must be a PDF")
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType != AllowedContentType {
		return fmt.Errorf("invalid content type, must be application/pdf")
	}

	return nil
}

func (h *candidate) upload(ctx *fiber.Ctx) error {
	cvFileHeader, err := ctx.FormFile("cv")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "cv file is required")
	}

	if err := validatePDFFile(cvFileHeader); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("cv validation failed: %s", err.Error()))
	}

	projectReportFileHeader, err := ctx.FormFile("project_report")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "project_report file is required")
	}

	if err := validatePDFFile(projectReportFileHeader); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("project_report validation failed: %s", err.Error()))
	}

	cvFile, err := cvFileHeader.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to open cv file")
	}
	defer cvFile.Close()

	cvBytes := make([]byte, cvFileHeader.Size)
	_, err = cvFile.Read(cvBytes)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to read cv file")
	}

	projectReportFile, err := projectReportFileHeader.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to open project_report file")
	}
	defer projectReportFile.Close()

	projectReportBytes := make([]byte, projectReportFileHeader.Size)
	_, err = projectReportFile.Read(projectReportBytes)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to read project_report file")
	}

	response, err := h.candidateService.Upload(ctx.Context(), cvBytes, projectReportBytes)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to upload files: %s", err.Error()))
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (h *candidate) evaluate(ctx *fiber.Ctx) error {
	var req dto.EvaluateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if req.CVFileID == 0 || req.ProjectReportFileID == 0 || req.JobTitle == "" {
		return fiber.NewError(fiber.StatusBadRequest, "cv_id, project_report_id, and job_title are required")
	}

	response, err := h.candidateService.Evaluate(ctx.Context(), &req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to create evaluation: %s", err.Error()))
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (h *candidate) result(ctx *fiber.Ctx) error {
	jobID, err := ctx.ParamsInt("id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid job id")
	}

	response, err := h.candidateService.GetResult(ctx.Context(), uint(jobID))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "job not found")
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

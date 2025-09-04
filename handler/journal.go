package handler

import (
	"context"
	"errors"
	"fiber-journal/domain"
	"fiber-journal/dto"
	"fiber-journal/helpers"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type JournalHandler struct {
	service domain.JournalService
	jwtKey  []byte
}

func NewJournalHandler(service domain.JournalService, jwtKey []byte) *JournalHandler {
	return &JournalHandler{service: service, jwtKey: jwtKey}
}

func (h *JournalHandler) CreateJournal(c *fiber.Ctx) error {
	var req dto.CreateJournalRequest

	authHeader := c.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	claims, err := helpers.ExtractToken(token, h.jwtKey)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "invalid token",
			"error": fiber.Map{
				"code":    "INVALID_PAYLOAD",
				"details": err.Error(),
			},
		})
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "invalid request payload",
			"error": fiber.Map{
				"code":    "INVALID_PAYLOAD",
				"details": err.Error(),
			},
		})
	}

	err = h.service.CreateJournal(context.Background(), &req, claims.UserID)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrInternalServerError,
			"message": "failed create journal",
			"error": fiber.Map{
				"code":    "FAILED_CREATE",
				"details": err.Error(),
			},
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "journal created successfully",
		"error":   nil,
	})
}

func (h *JournalHandler) DeleteJournal(c *fiber.Ctx) error {
	idParams := c.Params("id")
	idUint64, err := strconv.ParseUint(idParams, 10, 64)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "id is required",
			"error": fiber.Map{
				"code":    "ID_REQUIRED",
				"details": errors.New("id not found"),
			},
		})
	}

	id := uint(idUint64)
	err = h.service.DeleteJournal(context.Background(), id)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "failed to delete journal",
			"error": fiber.Map{
				"code":    "FAILED_DELETE",
				"details": err.Error(),
			},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  fiber.StatusOK,
		"message": "journal deleted successfully",
		"error":   nil,
	})
}

func (h *JournalHandler) UpdateJournal(c *fiber.Ctx) error {
	var req dto.UpdateJournalRequest

	idParams := c.Params("id")
	idUint64, err := strconv.ParseUint(idParams, 10, 64)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "id is required",
			"error": fiber.Map{
				"code":    "ID_REQUIRED",
				"details": errors.New("id not found"),
			},
		})
	}

	id := uint(idUint64)

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "invalid request payload",
			"error": fiber.Map{
				"code":    "INVALID_PAYLOAD",
				"details": err.Error(),
			},
		})
	}

	err = h.service.UpdateJournal(context.Background(), &req, id)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrInternalServerError,
			"message": "failed update journal",
			"error": fiber.Map{
				"code":    "FAILED_UPDATE",
				"details": err.Error(),
			},
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "journal updated successfully",
		"error":   nil,
	})
}

func (h *JournalHandler) FindJournalByID(c *fiber.Ctx) error {
	idParams := c.Params("id")
	idUint64, err := strconv.ParseUint(idParams, 10, 64)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "id is required",
			"data":    nil,
			"error": fiber.Map{
				"code":    "ID_REQUIRED",
				"details": errors.New("id not found"),
			},
		})
	}

	id := uint(idUint64)

	resp, err := h.service.FindJournalByID(context.Background(), id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  fiber.StatusInternalServerError,
			"message": "failed to retrieve journal",
			"data":    nil,
			"error": fiber.Map{
				"code":    "FAILED_RETRIEVE",
				"details": err.Error(),
			},
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "journal retrieved successfully",
		"data":    resp,
		"error":   nil,
	})
}

func (h *JournalHandler) FindJournalsByUser(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	claims, err := helpers.ExtractToken(token, h.jwtKey)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "login required",
			"data":    nil,
			"error": fiber.Map{
				"code":    "LOGIN_REQUIRED",
				"details": err.Error(),
			},
		})
	}
	journals, err := h.service.FindJournalByUser(context.Background(), claims.UserID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  fiber.StatusInternalServerError,
			"message": "failed to retrieve journals",
			"data":    nil,
			"error": fiber.Map{
				"code":    "FAILED_RETRIEVE",
				"details": err.Error(),
			},
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "journals retrieved successfully",
		"data":    journals,
		"error":   nil,
	})
}

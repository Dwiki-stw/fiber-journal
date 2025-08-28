package handler

import (
	"context"
	"fiber-journal/domain"
	"fiber-journal/dto"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService domain.AuthService
}

func NewAuthHandler(authService domain.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  fiber.StatusBadRequest,
			"message": "Invalid request payload",
			"data":    nil,
			"error": fiber.Map{
				"code":    "INVALID_PAYLOAD",
				"details": err.Error(),
			},
		})
	}

	resp, err := h.authService.Login(context.Background(), &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  fiber.StatusBadRequest,
			"message": "login failed",
			"data":    nil,
			"error": fiber.Map{
				"code":    "LOGIN_FAILED",
				"details": err.Error(),
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "user login successfully",
		"data":    resp,
		"error":   nil,
	})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "invalid request payload",
			"data":    nil,
			"error": fiber.Map{
				"code":    "INVALID_PAYLOAD",
				"details": err.Error(),
			},
		})
	}

	resp, err := h.authService.Register(context.Background(), &req)

	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"status":  fiber.ErrBadRequest,
			"message": "user register failed",
			"data":    nil,
			"error": fiber.Map{
				"code":    "REGISTER_FAILED",
				"details": err.Error(),
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  fiber.StatusCreated,
		"message": "user registered successfully",
		"data":    resp,
		"error":   nil,
	})
}

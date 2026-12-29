package helpers

import (
	"net/http"

	"go-fiber-starter/pkg/dtos"

	"github.com/gofiber/fiber/v3"
)

const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

func ResOK(c fiber.Ctx, message string, data any) error {
	return c.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  StatusSuccess,
		Message: message,
		Data:    data,
	})
}

func ResCreated(c fiber.Ctx, message string, data any) error {
	return c.Status(http.StatusCreated).JSON(dtos.Response[any]{
		Status:  StatusSuccess,
		Message: message,
		Data:    data,
	})
}

func ResError(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(dtos.Response[any]{
		Status:  StatusFailed,
		Message: message,
	})
}

func ResErrorWithData(c fiber.Ctx, status int, message string, data any) error {
	return c.Status(status).JSON(dtos.Response[any]{
		Status:  StatusFailed,
		Message: message,
		Data:    data,
	})
}

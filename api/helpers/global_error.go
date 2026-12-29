package helpers

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func GlobalErrorHandler(logger *zap.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		message := "internal server error"

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			code = fiberErr.Code

			switch code {
			case fiber.StatusNotFound:
				message = "not found"
			case fiber.StatusMethodNotAllowed:
				message = "method not allowed"
			default:
				if code >= http.StatusBadRequest && code < http.StatusInternalServerError {
					message = fiberErr.Message
				}
			}
		}

		if code >= http.StatusInternalServerError && logger != nil {
			logger.Error("unhandled request error", zap.Int("status", code), zap.Error(err))
		}

		return ResError(c, code, message)
	}
}

package middlewares

import (
	"go-fiber-starter/pkg/dtos"
	"go-fiber-starter/pkg/utils"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

const validatedBodyKey = "validatedBody"

// ValidateBody binds and validates the request body once, storing the typed DTO in Locals.
// Malformed requests return 400; validation failures return 422.
func ValidateBody[T any]() fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(T)

		if err := c.Bind().All(req); err != nil {
			return c.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "invalid request body",
				Data:    err.Error(),
			})
		}

		if err := utils.ValidateStruct(req); err != nil {
			return c.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "validation failed",
				Data:    utils.GetValidationErrMessages(err.Error()),
			})
		}

		c.Locals(validatedBodyKey, req)

		return c.Next()
	}
}

func GetValidatedBody[T any](c fiber.Ctx) (*T, bool) {
	body, ok := c.Locals(validatedBodyKey).(*T)
	return body, ok
}

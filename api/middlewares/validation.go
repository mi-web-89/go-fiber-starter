package middlewares

import (
	"go-fiber-starter/pkg/dtos"
	"go-fiber-starter/pkg/utils"
	"net/http"
	"reflect"

	"github.com/gofiber/fiber/v3"
)

func ValidateBody(dto any) fiber.Handler {
	return func(c fiber.Ctx) error {
		dtoType := reflect.TypeOf(dto).Elem()
		req := reflect.New(dtoType).Interface()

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

		c.Locals("validatedBody", req)

		return c.Next()
	}
}

func GetValidatedBody[T any](c fiber.Ctx) (*T, bool) {
	body, ok := c.Locals("validatedBody").(*T)
	return body, ok
}

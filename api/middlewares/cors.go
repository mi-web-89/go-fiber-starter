package middlewares

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

type CORSConfig struct {
	AllowedOrigins []string
}

func (c *CORSConfig) Init() fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins: c.AllowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	})
}

package utils

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
)

type ResponseUtil interface {
	RespondWithJSON(c *fiber.Ctx, code int, payload interface{}) error
}

type JSONResponseUtil struct{}

func (ru *JSONResponseUtil) RespondWithJSON(c *fiber.Ctx, code int, payload interface{}) error {

	response, err := json.Marshal(payload)
	if err != nil {

		return c.Status(fiber.StatusInternalServerError).JSON(map[string]string{"error": "Failed to marshal response"})
	}

	c.Set("Content-Type", "application/json")
	return c.Status(code).Send(response)
}

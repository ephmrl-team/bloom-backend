package media

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type MediaHandler struct {
	mediaApp MediaApp
}

func NewMediaHandler(mediaApp MediaApp) *MediaHandler {
	return &MediaHandler{mediaApp: mediaApp}
}

func writeAppError(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*domain.AppError); ok {
		return c.Status(appErr.Status).JSON(fiber.Map{
			"error":   appErr.Code,
			"message": appErr.Msg,
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error":   "internal_error",
		"message": "internal error",
	})
}

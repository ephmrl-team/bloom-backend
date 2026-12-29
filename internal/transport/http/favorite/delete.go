package favorite

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *FavoriteHandler) Delete(c *fiber.Ctx) error {
	userVal := c.Locals("session_user")
	user, ok := userVal.(*domain.User)
	if !ok {
		return fiber.ErrUnauthorized
	}

	if err := h.favoriteApp.Delete(c.Context(), user.ID, c.Params("id")); err != nil {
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
	return c.JSON(fiber.Map{"success": true})
}

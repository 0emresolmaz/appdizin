package handlers

import (
	"uygulamadizini/internal/app/dto"
	"uygulamadizini/internal/app/ports"
	"uygulamadizini/internal/shared"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService ports.IAuthService
}

func NewAuthHandler(authService ports.IAuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Refresh godoc
// @Summary      Yeni access token üret
// @Description  Refresh token kullanarak yeni bir access token üretir
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RefreshTokenDTO true "Refresh Token"
// @Success      200  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Failure      401  {object} shared.ServiceResponse
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var body dto.RefreshTokenDTO
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	token, err := h.authService.RefreshToken(c.Context(), body.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(shared.ServiceResponse{
			Code:    fiber.StatusUnauthorized,
			Message: "could not refresh token",
		})
	}

	return c.JSON(shared.ServiceResponse{
		Code:    200,
		Message: "token refreshed",
		Data:    token,
	})
}

// Logout godoc
// @Summary      Kullanıcı çıkışı
// @Description  Refresh token kullanarak oturumu sonlandırır
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RefreshTokenDTO true "Logout Token"
// @Success      200  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Failure      500  {object} shared.ServiceResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var body dto.RefreshTokenDTO
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	if err := h.authService.Logout(c.Context(), body.RefreshToken); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(shared.ServiceResponse{
			Code:    fiber.StatusInternalServerError,
			Message: "Could not logout",
		})
	}

	return c.JSON(shared.ServiceResponse{
		Code:    fiber.StatusOK,
		Message: "Logout successful",
	})
}

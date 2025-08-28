package handlers

import (
	"uygulamadizini/internal/app/dto"
	"uygulamadizini/internal/app/ports"
	"uygulamadizini/internal/shared"

	"github.com/gofiber/fiber/v2"
)

type AppHandler struct {
	appService ports.IAppService
}

func NewAppController(appService ports.IAppService) *AppHandler {
	return &AppHandler{
		appService: appService,
	}
}

func NewAppHandler(appService ports.IAppService) *AppHandler {
	return &AppHandler{
		appService: appService,
	}
}

// FindAll godoc
// @Summary      Tüm uygulamaları getir
// @Description  Sistemde kayıtlı tüm uygulamaları döner
// @Tags         apps
// @Produce      json
// @Success      200  {object} shared.ServiceResponse
// @Failure      500  {object} shared.ServiceResponse
// @Router       /apps [get]
func (c *AppHandler) FindAll(ctx *fiber.Ctx) error {
	apps, err := c.appService.GetAllApps()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(shared.ServiceResponse{
			Code:    fiber.StatusInternalServerError,
			Message: "Failed to fetch apps",
		})
	}
	return ctx.JSON(shared.ServiceResponse{
		Code:    fiber.StatusOK,
		Message: "Apps retrieved successfully",
		Data:    apps,
	})
}

// FindByName godoc
// @Summary      İsme göre uygulama ara
// @Description  Verilen isim query parametresine göre uygulama(lar)ı döner
// @Tags         apps
// @Produce      json
// @Param        name query string true "Uygulama adı"
// @Success      200  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Failure      404  {object} shared.ServiceResponse
// @Router       /apps/search [get]
func (c *AppHandler) FindByName(ctx *fiber.Ctx) error {
	name := ctx.Query("name")
	if name == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Query parameter 'name' is required",
		})
	}

	apps, err := c.appService.GetAppByName(name)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(shared.ServiceResponse{
			Code:    fiber.StatusNotFound,
			Message: "App with name " + name + " not found",
		})
	}
	return ctx.JSON(shared.ServiceResponse{
		Code:    fiber.StatusOK,
		Message: "App(s) retrieved successfully",
		Data:    apps,
	})

}

// Create godoc
// @Summary      Yeni uygulama ekle
// @Description  Sisteme yeni bir uygulama kaydeder
// @Tags         apps
// @Accept       json
// @Produce      json
// @Param        request body dto.AppDTO true "Yeni uygulama bilgileri"
// @Success      201  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Router       /apps [post]
func (c *AppHandler) Create(ctx *fiber.Ctx) error {
	var req dto.AppDTO
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid input",
		})
	}

	if req.Name == "" || req.Link == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Name and Link are required",
		})
	}

	if err := c.appService.RegisterNewApp(dto.AppDTO(req)); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(shared.ServiceResponse{
		Code:    fiber.StatusCreated,
		Message: "App created successfully",
	})
}

// Update godoc
// @Summary      Uygulama güncelle
// @Description  Sistemdeki bir uygulamayı günceller
// @Tags         apps
// @Accept       json
// @Produce      json
// @Param        request body dto.AppDTO true "Yeni uygulama bilgileri"
// @Success      201  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Router       /apps [put]
func (c *AppHandler) Update(ctx *fiber.Ctx) error {
	var req dto.AppDTO
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid input",
		})
	}

	if req.Name == "" || req.Link == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Name and Link are required",
		})
	}

	if err := c.appService.UpdateApp(dto.AppDTO(req)); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(shared.ServiceResponse{
		Code:    fiber.StatusOK,
		Message: "App updated successfully",
	})
}

// Delete godoc
// @Summary      Uygulama silme
// @Description  Verilen isimdeki uygulamayı siler
// @Tags         apps
// @Produce      json
// @Param        name query string true "Uygulama adı"
// @Success      200  {object} shared.ServiceResponse
// @Failure      400  {object} shared.ServiceResponse
// @Failure      404  {object} shared.ServiceResponse
// @Router       /apps/{name} [delete]
func (c *AppHandler) Delete(ctx *fiber.Ctx) error {
	name := ctx.Params("name")
	if name == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(shared.ServiceResponse{
			Code:    fiber.StatusBadRequest,
			Message: "Parameter 'name' is required",
		})
	}

	err := c.appService.DeleteApp(name)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(shared.ServiceResponse{
			Code:    fiber.StatusInternalServerError,
			Message: "Deletion is failed",
		})
	}
	return ctx.JSON(shared.ServiceResponse{
		Code:    fiber.StatusOK,
		Message: "App is deleted successfully",
	})

}

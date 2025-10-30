package location_handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"test_TJ/shared/core/model"
	"test_TJ/shared/core/service/location_service/location_service_impl"
)

type LocationHandler struct {
	svc      *location_service_impl.LocationService
	validate *validator.Validate
}

func NewLocationHandler(svc *location_service_impl.LocationService) *LocationHandler {
	return &LocationHandler{
		svc:      svc,
		validate: validator.New(),
	}
}

// RegisterRoutes initializes routes for this handler
func (h *LocationHandler) RegisterRoutes(r fiber.Router) {
	r.Get("/vehicles/:vehicle_id/history", h.GetVechicleLocationHistory)
	r.Get("/vehicles/:vehicle_id/location", h.GetVechicleLocation)
}

func (h *LocationHandler) GetVechicleLocation(c *fiber.Ctx) error {
	id := c.Params("vehicle_id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Vehicle ID is required",
		})
	}

	response, err := h.svc.GetVehicleLocation(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func (h *LocationHandler) GetVechicleLocationHistory(c *fiber.Ctx) error {
	var request model.GetVehicleLocationHistoryRequest

	id := c.Params("vehicle_id")
	start := c.Query("start")
	end := c.Query("end")

	request = model.GetVehicleLocationHistoryRequest{
		VehicleID: id,
		Start:     start,
		End:       end,
	}

	//validate request
	err := h.validate.Struct(request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	response, err := h.svc.GetVehicleLocationHistory(request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

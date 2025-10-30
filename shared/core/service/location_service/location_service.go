package location_service

import "test_TJ/shared/core/model"

type ILocationService interface {
	CreateVehicleLocation(request model.CreateVehicleLocationRequest) error
	GetVehicleLocation(id string) (model.GetVehicleLocationResponse, error)
	GetVehicleLocationHistory(request model.GetVehicleLocationHistoryRequest) ([]model.GetVehicleLocationResponse, error)
}

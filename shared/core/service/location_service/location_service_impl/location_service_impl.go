package location_service_impl

import (
	"log"
	"test_TJ/shared/core/model"
	repositories "test_TJ/shared/core/repository"
	"test_TJ/shared/core/service"
	"test_TJ/shared/core/service/location_service"
	"test_TJ/shared/event/rabbitmq_event/publisher"
	"test_TJ/shared/util"
)

type LocationService struct {
	location_service.ILocationService
	service.BaseService
}

func NewService(repository repositories.IBaseRepository, publisher *publisher.Publisher) *LocationService {
	return &LocationService{
		BaseService: service.BaseService{
			Repository: repository,
			Publisher:  publisher,
		},
	}
}

func (s *LocationService) CreateVehicleLocation(request model.CreateVehicleLocationRequest) error {

	//save to db
	tx := s.Repository.GetDBPostgres(nil)

	location := model.VehicleLocation{
		VehicleID: request.VehicleID,
		Longitude: request.Longitude,
		Latitude:  request.Latitude,
		Timestamp: request.Timestamp,
	}

	err := s.Repository.CreateVehicleLocation(tx, location)
	if err != nil {
		return err
	}
	//do logic for check long lat distance

	lat, lng := util.RandomPointWithinRadius(request.Latitude, request.Longitude, 50)

	distance := util.CalculateDistance(request.Latitude, request.Longitude, lat, lng)
	log.Println("distance", distance)

	if distance <= 50 {
		log.Println("✅ Within 50m radius")

		req := model.GeofenceAlertRequest{
			VehicleId: request.VehicleID,
			Event:     "geofence_entry",
			Location: model.Location{
				Longitude: request.Longitude,
				Latitude:  request.Latitude,
			},
			Timestamp: request.Timestamp,
		}
		err = s.Publisher.Publish(req, "geofence_alerts", "fleet.events")
		if err != nil {
			log.Printf("[RabbitMQ] ❌ Publish failed: %v\n", err.Error())
			return err
		}
		log.Printf("[RabbitMQ] ✅ Publish Success: %v\n", req)

	}

	return nil
}

func (s *LocationService) GetVehicleLocation(id string) (model.GetVehicleLocationResponse, error) {
	var response model.GetVehicleLocationResponse
	//get from db
	tx := s.Repository.GetDBPostgres(nil)
	location, err := s.Repository.GetVehicleLocation(tx, id)
	if err != nil {
		return response, err
	}

	response = model.GetVehicleLocationResponse{
		VehicleID: location.VehicleID,
		Longitude: location.Longitude,
		Latitude:  location.Latitude,
		Timestamp: location.Timestamp,
	}

	return response, nil
}

func (s *LocationService) GetVehicleLocationHistory(request model.GetVehicleLocationHistoryRequest) ([]model.GetVehicleLocationResponse, error) {
	var response []model.GetVehicleLocationResponse
	//get from db
	tx := s.Repository.GetDBPostgres(nil)
	locations, err := s.Repository.GetVehicleLocationHistory(tx, request)
	if err != nil {
		return response, err
	}

	for _, v := range locations {
		temp := model.GetVehicleLocationResponse{
			VehicleID: v.VehicleID,
			Longitude: v.Longitude,
			Latitude:  v.Latitude,
			Timestamp: v.Timestamp,
		}

		response = append(response, temp)

	}

	return response, nil
}

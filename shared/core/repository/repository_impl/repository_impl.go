/*
Package repository_impl is used to define methods that implemented repository interface to retrieve data with specific data source
*/
package repository_impl

import (
	"gorm.io/gorm"
	"test_TJ/shared/core/model"
	repositories "test_TJ/shared/core/repository"
	"test_TJ/shared/data_source/postgresql"
)

// Repository struct is used to store every data source connections.
type Repository struct {
	repositories.IBaseRepository
	PostgresDatasource *postgresql.PostgresDatasource
}

// NewRepository is to initiate new repository.
func NewRepository(postgresDatasource *postgresql.PostgresDatasource) *Repository {
	return &Repository{
		PostgresDatasource: postgresDatasource,
	}
}

// ! ================================================== [ INIT ] ==================================================

// GetDBPostgres is to initiate new connection using postgres data source via Gorm.
func (r *Repository) GetDBPostgres(tx *gorm.DB) (db *gorm.DB) {
	return r.PostgresDatasource.GetDB(tx)
}

func (r *Repository) CreateVehicleLocation(tx *gorm.DB, location model.VehicleLocation) error {
	return tx.Create(&location).Error
}

func (r *Repository) GetVehicleLocation(tx *gorm.DB, id string) (model.VehicleLocation, error) {
	var location model.VehicleLocation
	if err := tx.Where("vehicle_id = ?", id).Order("timestamp DESC").First(&location).Error; err != nil {
		return location, err
	}
	return location, nil
}

func (r *Repository) GetVehicleLocationHistory(tx *gorm.DB, request model.GetVehicleLocationHistoryRequest) ([]model.VehicleLocation, error) {
	var locations []model.VehicleLocation
	if err := tx.Where("vehicle_id = ? AND timestamp BETWEEN  ? AND ? ", request.VehicleID, request.Start, request.End).Order("timestamp DESC").Find(&locations).Error; err != nil {
		return locations, err
	}
	return locations, nil
}

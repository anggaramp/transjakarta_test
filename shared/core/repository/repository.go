/*
Package repositories is used to define interface of all repository methods to retrieve data for service
*/
package repositories

import (
	"gorm.io/gorm"
	"test_TJ/shared/core/model"
)

// IBaseRepository represent method that should be handled with any data source. this interface is implemeted by data source
type IBaseRepository interface {
	GetDBPostgres(tx *gorm.DB) (db *gorm.DB)
	CreateVehicleLocation(tx *gorm.DB, location model.VehicleLocation) error
	GetVehicleLocation(tx *gorm.DB, id string) (model.VehicleLocation, error)
	GetVehicleLocationHistory(tx *gorm.DB, request model.GetVehicleLocationHistoryRequest) ([]model.VehicleLocation, error)
}

package model

type VehicleLocation struct {
	VehicleID string  `gorm:"index;size:50;not null" json:"vehicle_id"`
	Latitude  float64 `gorm:"type:decimal(10,7);not null" json:"latitude"`
	Longitude float64 `gorm:"type:decimal(10,7);not null" json:"longitude"`
	Timestamp int64   `gorm:"not null" json:"timestamp"`
}

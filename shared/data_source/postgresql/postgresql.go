package postgresql

import (
	"gorm.io/gorm"
	"test_TJ/shared/core/model"
)

type PostgresDatasource struct {
	Client *gorm.DB
}

func NewPostgresql(client *gorm.DB) *PostgresDatasource {
	return &PostgresDatasource{
		Client: client,
	}
}

func (p *PostgresDatasource) GetDB(tx *gorm.DB) (db *gorm.DB) {
	if nil != tx {
		db = tx
	} else {
		db = p.Client
	}

	return
}

func (p *PostgresDatasource) AutoMigration() (err error) {
	err = p.Client.AutoMigrate(
		&model.VehicleLocation{},
	)

	return
}

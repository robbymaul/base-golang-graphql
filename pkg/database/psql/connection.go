package databasepsql

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connection(dsn string, config *gorm.Config) (*gorm.DB, error) {
	conn, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

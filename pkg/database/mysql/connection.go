package databasemysql

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connection(dsn string, config *gorm.Config) (*gorm.DB, error) {
	fmt.Println(dsn)
	conn, err := gorm.Open(mysql.Open(dsn), config)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

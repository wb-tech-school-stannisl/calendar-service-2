package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dbDsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dbDsn), &gorm.Config{})
}

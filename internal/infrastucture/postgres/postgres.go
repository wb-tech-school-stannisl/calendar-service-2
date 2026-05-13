package postgres

import (
	calendarrepository "calendar-service/internal/repository/calendar"
	"context"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(ctx context.Context, dbDsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dbDsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.WithContext(ctx).AutoMigrate(calendarrepository.Event{}); err != nil {
		return nil, err
	}

	return db, nil
}

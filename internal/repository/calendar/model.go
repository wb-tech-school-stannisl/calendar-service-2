package calendar

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	gorm.Model
	UserID   uint      `gorm:"not null;column:user_id"`
	Title    string    `gorm:"not null;column:title"`
	Date     time.Time `gorm:"not null;column:date"`
	Status   string    `gorm:"not null;column:status"`
	Reminded bool      `gorm:"not null;column:remined"`
}

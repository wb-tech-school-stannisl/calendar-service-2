package domain

import (
	"time"
)

type Event struct {
	ID        uint
	UserID    uint
	Title     string
	Date      time.Time
	Status    string
	Reminded  bool
	CreatedAt time.Time
}

package domain

import (
	"calendar-service/internal/dto/event"
	"time"

	"gorm.io/gorm"
)

type CalendarEvent struct {
	gorm.Model
	UserId uint      `gorm:"not null;column:user_id"`
	Title  string    `gorm:"not null;column:title" json:"title"`
	Date   time.Time `gorm:"not null;column:date"`
}

func (e *CalendarEvent) ToDTO() *event.EventResponse {
	return &event.EventResponse{
		ID:    e.ID,
		Title: e.Title,
		Date:  e.Date.Format("2006-01-02"),
	}
}

func ToListDTO(events []CalendarEvent) *event.EventListResponse {
	resp := make([]event.EventResponse, len(events))
	for i, event := range events {
		resp[i] = *event.ToDTO()
	}
	return &event.EventListResponse{
		Events: resp,
		Total:  len(resp),
	}
}

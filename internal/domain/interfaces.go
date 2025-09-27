package domain

import (
	"calendar-service/internal/dto/event"
	"context"
	"time"
)

type CalendarRepository interface {
	GetAllByUserId(ctx context.Context, userId uint) ([]CalendarEvent, error)
	Create(ctx context.Context, event *CalendarEvent) error
	Update(ctx context.Context, event *CalendarEvent) error
	Delete(ctx context.Context, eventId uint) error
	GetByID(ctx context.Context, eventID uint) (*CalendarEvent, error)
	GetByDateRange(ctx context.Context, userID uint, start, end time.Time) ([]CalendarEvent, error)
}

// CalendarService определяет бизнес-логику работы с событиями
type CalendarService interface {
	// Форматирование
	FormatEventResponse(event *CalendarEvent) *event.EventResponse
	FormatEventsListResponse(events []CalendarEvent) *event.EventListResponse
}

// CalendarUseCase определяет сценарии использования календаря
type CalendarUseCase interface {
	// Основные операции CRUD
	CreateEvent(ctx context.Context, req *event.CreateEventRequest) (*event.EventResponse, error)
	ListEventsForId(ctx context.Context, userId uint) (*event.EventListResponse, error)
	UpdateEvent(ctx context.Context, req *event.UpdateEventRequest) (*event.EventResponse, error)
	DeleteEvent(ctx context.Context, eventID uint) error

	GetEventsForDay(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error)
	GetEventsForWeek(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error)
	GetEventsForMonth(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error)
}

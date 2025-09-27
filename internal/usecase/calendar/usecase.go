package calendar

import (
	"calendar-service/internal/domain"
	"calendar-service/internal/dto/event"
	"context"
	"fmt"
	"time"
)

type calendarUsecase struct {
	calendarRepo domain.CalendarRepository
}

func NewUseCase(repo domain.CalendarRepository) domain.CalendarUseCase {
	return &calendarUsecase{
		calendarRepo: repo,
	}
}

func (cu *calendarUsecase) ListEventsForId(ctx context.Context, userId uint) (*event.EventListResponse, error) {
	events, err := cu.calendarRepo.GetAllByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}

	return domain.ToListDTO(events), nil
}

func (cu *calendarUsecase) CreateEvent(ctx context.Context, req *event.CreateEventRequest) (*event.EventResponse, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %v", date)
	}

	createdEvent := domain.CalendarEvent{
		Title:  req.Title,
		Date:   date,
		UserId: req.UserId,
	}

	if err := cu.calendarRepo.Create(ctx, &createdEvent); err != nil {
		return nil, err
	}

	return createdEvent.ToDTO(), nil
}

func (cu *calendarUsecase) UpdateEvent(ctx context.Context, req *event.UpdateEventRequest) (*event.EventResponse, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %v", date)
	}

	existingEvent, err := cu.calendarRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if existingEvent.UserId != req.UserId {
		return nil, fmt.Errorf("not authorized to update this event")
	}

	existingEvent.Title = req.Title
	existingEvent.Date = date

	if err := cu.calendarRepo.Update(ctx, existingEvent); err != nil {
		return nil, err
	}

	return existingEvent.ToDTO(), nil
}

func (cu *calendarUsecase) DeleteEvent(ctx context.Context, eventID uint) error {
	return cu.calendarRepo.Delete(ctx, eventID)
}

func (cu *calendarUsecase) GetEventsByPeriod(ctx context.Context, userID uint, start, end time.Time) (*event.EventListResponse, error) {
	events, err := cu.calendarRepo.GetByDateRange(ctx, userID, start, end)
	if err != nil {
		return nil, err
	}

	return domain.ToListDTO(events), nil
}

func (cu *calendarUsecase) GetEventsForDay(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(24 * time.Hour)
	return cu.GetEventsByPeriod(ctx, userID, start, end)
}

func (cu *calendarUsecase) GetEventsForWeek(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(7 * 24 * time.Hour)
	return cu.GetEventsByPeriod(ctx, userID, start, end)
}

func (cu *calendarUsecase) GetEventsForMonth(ctx context.Context, userID uint, date time.Time) (*event.EventListResponse, error) {
	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
	end := start.AddDate(0, 1, 0)
	return cu.GetEventsByPeriod(ctx, userID, start, end)
}

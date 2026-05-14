package calendar

import (
	calendardomain "calendar-service/internal/domain"
	calendarrepository "calendar-service/internal/repository/calendar"
	"context"
	"errors"
	"fmt"
	"time"
)

type Service struct {
	calendarRepo *calendarrepository.Repository
	reminder     *Worker
}

func NewUseCase(repo *calendarrepository.Repository, reminder *Worker) *Service {
	return &Service{
		calendarRepo: repo,
		reminder:     reminder,
	}
}

func (s *Service) ListEventsForId(ctx context.Context, userID uint) ([]calendardomain.Event, error) {
	events, err := s.calendarRepo.GetAllByUserId(ctx, userID)
	if err != nil {
		return nil, err
	}

	return events, nil
}

func (s *Service) CreateEvent(ctx context.Context, event *calendardomain.Event) (*calendardomain.Event, error) {
	if err := s.calendarRepo.Save(ctx, event); err != nil {
		return nil, err
	}

	s.reminder.Schedule(event)

	return event, nil
}

func (s *Service) UpdateEvent(ctx context.Context, event *calendardomain.Event) (*calendardomain.Event, error) {
	existingEvent, err := s.calendarRepo.GetByID(ctx, event.ID)
	if err != nil {
		return nil, err
	}

	if existingEvent.UserID != event.UserID {
		// TODO: wrap errors.New as a Sentinel Error
		return nil, fmt.Errorf("update event: %w", errors.New("not permitted to update event"))
	}

	existingEvent.Title = event.Title
	existingEvent.Date = event.Date

	if err := s.calendarRepo.Update(ctx, existingEvent); err != nil {
		return nil, err
	}

	return existingEvent, nil
}

func (s *Service) DeleteEvent(ctx context.Context, eventID uint) error {
	return s.calendarRepo.Delete(ctx, eventID)
}

func (s *Service) GetEventsByPeriod(ctx context.Context, userID uint, start, end time.Time) ([]calendardomain.Event, error) {
	events, err := s.calendarRepo.GetByDateRange(ctx, userID, start, end)
	if err != nil {
		return nil, err
	}

	return events, nil
}

func (s *Service) GetEventsForDay(ctx context.Context, userID uint, date time.Time) ([]calendardomain.Event, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(24 * time.Hour)
	return s.GetEventsByPeriod(ctx, userID, start, end)
}

func (s *Service) GetEventsForWeek(ctx context.Context, userID uint, date time.Time) ([]calendardomain.Event, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(7 * 24 * time.Hour)
	return s.GetEventsByPeriod(ctx, userID, start, end)
}

func (s *Service) GetEventsForMonth(ctx context.Context, userID uint, date time.Time) ([]calendardomain.Event, error) {
	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
	end := start.AddDate(0, 1, 0)
	return s.GetEventsByPeriod(ctx, userID, start, end)
}

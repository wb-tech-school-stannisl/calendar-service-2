package calendar

import (
	calendardomain "calendar-service/internal/domain"
	"time"
)

func toDTO(e *calendardomain.Event) *EventResponse {
	return &EventResponse{
		ID:    e.ID,
		Title: e.Title,
		Date:  e.Date.Format("2006-01-02"),
	}
}

func toListDTO(events []calendardomain.Event) *EventListResponse {
	resp := make([]EventResponse, len(events))
	for i, event := range events {
		resp[i] = *toDTO(&event)
	}
	return &EventListResponse{
		Events: resp,
		Total:  len(resp),
	}
}

func updateReqToDomain(m UpdateEventRequest) (*calendardomain.Event, error) {
	date, err := time.Parse("2006-01-02", m.Date)
	if err != nil {
		return nil, err
	}

	return &calendardomain.Event{
		ID:     m.ID,
		UserID: m.UserID,
		Title:  m.Title,
		Date:   date,
	}, nil
}

func createReqToDomain(m CreateEventRequest) (*calendardomain.Event, error) {
	date, err := time.Parse("2006-01-02", m.Date)
	if err != nil {
		return nil, err
	}

	return &calendardomain.Event{
		UserID: m.UserID,
		Title:  m.Title,
		Date:   date,
	}, nil
}

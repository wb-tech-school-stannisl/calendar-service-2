package calendar

import "calendar-service/internal/domain"

func toDomain(m Event) domain.Event {
	return domain.Event{
		ID:       m.ID,
		UserID:   m.UserID,
		Title:    m.Title,
		Date:     m.Date,
		Status:   m.Status,
		Reminded: m.Reminded,
	}
}

func toModel(e domain.Event) Event {
	return Event{
		UserID:   e.UserID,
		Title:    e.Title,
		Date:     e.Date,
		Status:   e.Status,
		Reminded: e.Reminded,
	}
}

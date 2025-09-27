package calendar

import (
	"calendar-service/internal/domain"
	"context"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetAll(ctx context.Context) ([]domain.CalendarEvent, error) {
	var events []domain.CalendarEvent
	err := r.db.WithContext(ctx).Find(&events).Error

	return events, err
}

func (r *Repository) GetAllByUserId(ctx context.Context, userId uint) ([]domain.CalendarEvent, error) {
	var events []domain.CalendarEvent
	err := r.db.WithContext(ctx).Where("user_id = ?", userId).Find(&events).Error

	return events, err
}

func (r *Repository) Create(ctx context.Context, event *domain.CalendarEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *Repository) Update(ctx context.Context, event *domain.CalendarEvent) error {
	return r.db.WithContext(ctx).Save(event).Error
}

func (r *Repository) Delete(ctx context.Context, eventId uint) error {
	return r.db.WithContext(ctx).Delete(&domain.CalendarEvent{}, eventId).Error
}

func (r *Repository) GetByID(ctx context.Context, eventID uint) (*domain.CalendarEvent, error) {
	var event domain.CalendarEvent
	err := r.db.WithContext(ctx).First(&event, eventID).Error
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (r *Repository) GetByDateRange(ctx context.Context, userID uint, start, end time.Time) ([]domain.CalendarEvent, error) {
	var events []domain.CalendarEvent
	err := r.db.WithContext(ctx).Where("user_id = ? AND date >= ? AND date < ?", userID, start, end).Find(&events).Error
	if err != nil {
		return nil, err
	}

	return events, nil
}

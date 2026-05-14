package calendar

import (
	calendardomain "calendar-service/internal/domain"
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

func (r *Repository) GetAll(ctx context.Context) ([]calendardomain.Event, error) {
	var events []Event
	err := r.db.WithContext(ctx).Find(&events).Error

	dEvents := make([]calendardomain.Event, len(events))
	for i, event := range events {
		dEvents[i] = toDomain(event)
	}

	return dEvents, err
}

func (r *Repository) GetAllByUserId(ctx context.Context, userId uint) ([]calendardomain.Event, error) {
	var events []Event
	err := r.db.WithContext(ctx).Where("user_id = ?", userId).Find(&events).Error

	dEvents := make([]calendardomain.Event, len(events))
	for i, event := range events {
		dEvents[i] = toDomain(event)
	}

	return dEvents, err
}

func (r *Repository) Save(ctx context.Context, event *calendardomain.Event) error {
	e := toModel(*event)
	return r.db.WithContext(ctx).Create(&e).Error
}

func (r *Repository) Update(ctx context.Context, event *calendardomain.Event) error {
	e := toModel(*event)
	return r.db.WithContext(ctx).Save(&e).Error
}

func (r *Repository) Delete(ctx context.Context, eventId uint) error {
	return r.db.WithContext(ctx).Delete(&Event{}, eventId).Error
}

func (r *Repository) GetByID(ctx context.Context, eventID uint) (*calendardomain.Event, error) {
	var event Event

	err := r.db.WithContext(ctx).First(&event, eventID).Error
	if err != nil {
		return nil, err
	}

	dEvent := toDomain(event)

	return &dEvent, nil
}

func (r *Repository) GetByDateRange(ctx context.Context, userID uint, start, end time.Time) ([]calendardomain.Event, error) {
	var events []Event

	err := r.db.WithContext(ctx).Where("user_id = ? AND date >= ? AND date < ?", userID, start, end).Find(&events).Error
	if err != nil {
		return nil, err
	}

	dEvents := make([]calendardomain.Event, len(events))
	for i, event := range events {
		dEvents[i] = toDomain(event)
	}

	return dEvents, err
}

func (r *Repository) GetExpired(ctx context.Context, end time.Time) ([]calendardomain.Event, error) {
	var events []Event

	err := r.db.WithContext(ctx).Where("date < ? AND status <> 'archived'", end).Find(&events).Error
	if err != nil {
		return nil, err
	}

	dEvents := make([]calendardomain.Event, len(events))
	for i, event := range events {
		dEvents[i] = toDomain(event)
	}

	return dEvents, err
}

func (r *Repository) ArchiveBatch(ctx context.Context, ids []uint, maxBatch int) error {
	return r.db.WithContext(ctx).
		Model(&Event{}).
		Where("id IN ?", ids).
		Update("status", "archived").
		Limit(maxBatch).
		Error
}

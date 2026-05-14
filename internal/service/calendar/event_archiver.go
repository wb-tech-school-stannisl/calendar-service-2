package calendar

import (
	calendardomain "calendar-service/internal/domain"
	"calendar-service/internal/logger"
	"calendar-service/internal/repository/calendar"
	"context"
	"fmt"
	"time"
)

type EventProcessor struct {
	repo *calendar.Repository
	log  *logger.AsyncLogger
}

func NewEventProcessor(repo *calendar.Repository, asyncLogger *logger.AsyncLogger) *EventProcessor {
	return &EventProcessor{
		repo: repo,
		log:  asyncLogger,
	}
}

func (archiver *EventProcessor) Run(ctx context.Context, checkInterval int) error {
	ticker := time.NewTicker(time.Duration(checkInterval) * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := archiver.archiveExpired(ctx); err != nil {
				archiver.log.Error("archive expired", "error", err)
			}
		case <-ctx.Done():
			return nil
		}
	}
}

func (archiver *EventProcessor) archiveExpired(ctx context.Context) error {
	const maxBatch = 100

	for {
		events, err := archiver.repo.GetExpired(ctx, time.Now())
		if err != nil {
			return fmt.Errorf("archive expired: %w", err)
		}

		if len(events) == 0 {
			return nil
		}
		archiver.log.Info("starting archiving", "len_to_archive", len(events))
		// Push to remind queue

		ids := extractIDs(events)
		if err := archiver.repo.ArchiveBatch(ctx, ids, maxBatch); err != nil {
			return fmt.Errorf("expire ids: %w", err)
		}
	}
}

func extractIDs(events []calendardomain.Event) []uint {
	ids := make([]uint, len(events))
	for i, event := range events {
		ids[i] = event.ID
	}
	return ids
}

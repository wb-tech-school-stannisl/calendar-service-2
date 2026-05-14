package calendar

import (
	"calendar-service/internal/domain"
	"calendar-service/internal/logger"
	"context"
	"time"
)

type Task struct {
	EventID  uint
	UserID   uint
	Title    string
	RemindAt time.Time
}

type Worker struct {
	ch     chan Task
	logger *logger.AsyncLogger // твой асинхронный логгер
}

func NewWorker(logger *logger.AsyncLogger) *Worker {
	return &Worker{
		ch:     make(chan Task, 100),
		logger: logger,
	}
}

func (w *Worker) Schedule(event *domain.Event) {
	w.logger.Info("Scheduled", "event_id", event.ID)
	w.ch <- Task{
		EventID:  event.ID,
		UserID:   event.UserID,
		Title:    event.Title,
		RemindAt: event.Date,
	}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case task := <-w.ch:
			go w.handle(ctx, task)
		case <-ctx.Done():
			return
		}
	}
}

func (w *Worker) handle(ctx context.Context, task Task) {
	delay := time.Until(task.RemindAt)
	if delay <= 0 {
		w.logger.Error("reminder skipped, time already passed",
			"eventID", task.EventID,
		)
		return
	}

	select {
	case <-time.After(delay):
		w.logger.Info("reminder fired",
			"eventID", task.EventID,
			"userID", task.UserID,
			"title", task.Title,
		)
	case <-ctx.Done():
		return
	}
}

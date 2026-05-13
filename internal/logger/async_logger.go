package logger

import (
	"context"
	"fmt"
	"log/slog"
)

type logRecord struct {
	level   slog.Level
	message string
	args    []any
}

type AsyncLogger struct {
	logQueue chan logRecord
	log      *slog.Logger
}

func NewAsyncLogger(ctx context.Context, log *slog.Logger, logQueueLength int) (*AsyncLogger, error) {
	if logQueueLength < 1 {
		return nil, fmt.Errorf("invalid log queue length: %d", logQueueLength)
	}

	l := &AsyncLogger{
		log:      log,
		logQueue: make(chan logRecord, logQueueLength),
	}

	go l.run(ctx)

	return l, nil
}

func (l *AsyncLogger) run(ctx context.Context) {
	for {
		select {
		case record := <-l.logQueue:
			l.log.Log(ctx, record.level, record.message, record.args...)
		case <-ctx.Done():
			return
		}
	}
}

func (l *AsyncLogger) Info(msg string, args ...any) {
	l.logQueue <- logRecord{level: slog.LevelInfo, message: msg, args: args}
}

func (l *AsyncLogger) Error(msg string, args ...any) {
	l.logQueue <- logRecord{level: slog.LevelError, message: msg, args: args}
}

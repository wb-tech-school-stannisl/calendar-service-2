package app

import (
	"calendar-service/config"
	"calendar-service/internal/infrastucture/postgres"
	"calendar-service/internal/logger"
	calendarrepository "calendar-service/internal/repository/calendar"
	calendarservice "calendar-service/internal/service/calendar"
	calendarhandler "calendar-service/internal/transport/http/calendar"
	calendarrouter "calendar-service/internal/transport/http/router"
	"context"
	"os"

	"gorm.io/gorm"
)

type diContainer struct {
	ctx context.Context
	cfg *config.Config
	log *logger.AsyncLogger

	db *gorm.DB

	repo *calendarrepository.Repository

	service   *calendarservice.Service
	processor *calendarservice.EventProcessor
	reminder  *calendarservice.Worker

	handler *calendarhandler.EventHandler

	router *calendarrouter.Router
}

func newDiContainer(ctx context.Context, cfg *config.Config, log *logger.AsyncLogger) *diContainer {
	return &diContainer{
		ctx: ctx,
		cfg: cfg,
		log: log,
	}
}

func (d *diContainer) DB() *gorm.DB {
	if d.db != nil {
		return d.db
	}

	db, err := postgres.Connect(d.ctx, d.cfg.DbDSN)
	if err != nil {
		d.log.Info("di container: failed to connect to database", "error", err)
		os.Exit(1)
	}

	d.db = db

	return db
}

func (d *diContainer) EventProcessor() *calendarservice.EventProcessor {
	if d.processor != nil {
		return d.processor
	}

	d.processor = calendarservice.NewEventProcessor(d.CalendarRepository(), d.log)
	return d.processor
}

func (d *diContainer) CalendarRepository() *calendarrepository.Repository {
	if d.repo != nil {
		return d.repo
	}

	d.repo = calendarrepository.New(d.DB())
	return d.repo
}

func (d *diContainer) CalendarService() *calendarservice.Service {
	if d.service != nil {
		return d.service
	}

	d.service = calendarservice.NewUseCase(d.CalendarRepository(), d.Reminder())
	return d.service
}

func (d *diContainer) CalendarHandler() *calendarhandler.EventHandler {
	if d.handler != nil {
		return d.handler
	}

	d.handler = calendarhandler.NewEventHandler(d.CalendarService())
	return d.handler
}

func (d *diContainer) Router() *calendarrouter.Router {
	if d.router != nil {
		return d.router
	}

	d.router = calendarrouter.NewRouter(d.CalendarHandler())

	return d.router
}

func (d *diContainer) Reminder() *calendarservice.Worker {
	if d.reminder != nil {
		return d.reminder
	}

	d.reminder = calendarservice.NewWorker(d.log)
	return d.reminder
}

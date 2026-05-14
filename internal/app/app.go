package app

import (
	"calendar-service/config"
	"calendar-service/internal/logger"
	"context"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

type App struct {
	server *http.Server
	di     *diContainer
	log    *logger.AsyncLogger
	cfg    *config.Config
}

func NewApp(ctx context.Context, cfg *config.Config, log *logger.AsyncLogger) *App {
	a := &App{
		di:  newDiContainer(ctx, cfg, log),
		log: log,
		cfg: cfg,
	}

	a.server = &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: a.di.Router().Handler(),
	}

	return a
}

func (a *App) Run(ctx context.Context) error {
	errg, ctx := errgroup.WithContext(ctx)

	errg.Go(func() error {
		a.log.Info("starting server")
		if err := a.server.ListenAndServe(); err != nil {
			return err
		}
		return nil
	})

	errg.Go(func() error {
		a.log.Info("starting event archiver")
		return a.di.EventProcessor().Run(ctx, 10)
	})

	errg.Go(func() error {
		<-ctx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		return a.Close(ctx)
	})

	return errg.Wait()
}

func (a *App) Close(ctx context.Context) error {
	a.log.Info("shutting down server")
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}

	db, err := a.di.DB().DB()
	if err != nil {
		return err
	}

	if err := db.Close(); err != nil {
		return err
	}

	return nil
}

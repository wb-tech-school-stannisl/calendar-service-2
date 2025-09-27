package main

import (
	"calendar-service/config"
	"calendar-service/internal/domain"
	"calendar-service/internal/repository/calendar"
	"calendar-service/internal/transport/controller"
	"calendar-service/internal/transport/router"
	calendarUseCase "calendar-service/internal/usecase/calendar"
	"calendar-service/pkg/db"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DbDSN)
	if err != nil {
		log.Fatalf("failed to initialize db: %s", err.Error())
	}

	if err := database.AutoMigrate(&domain.CalendarEvent{}); err != nil {
		log.Fatalf("failed to migrate database: %s", err.Error())
	}

	eventRepo := calendar.New(database)
	eventUseCase := calendarUseCase.NewUseCase(eventRepo)
	eventContoller := controller.NewEventController(eventUseCase)

	r := router.NewRouter(eventContoller)
	r.SetupRoutes()

	quit := make(chan os.Signal, 1)
	serverError := make(chan error, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := r.Run(":" + cfg.Port); err != nil {
			serverError <- err
		}
	}()

	log.Printf("Server is running on port %s", cfg.Port)

	select {
	case <-quit:
		log.Println("Shutting down server by signal...")
	case err := <-serverError:
		log.Printf("Shutting down server due to error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := r.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	sqlDB, err := database.DB()

	if err != nil {
		log.Printf("Error getting DB insctance: %v", err)
	} else {
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing DB: %v", err)
		}
	}

	log.Println("Server exited succesfully")
}

package router

import (
	"calendar-service/internal/transport/controller"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Router struct {
	server          *http.Server
	engine          *gin.Engine
	eventController *controller.EventController
}

func NewRouter(eventController *controller.EventController) *Router {

	return &Router{
		engine:          gin.New(),
		eventController: eventController,
	}
}

func (r *Router) Shutdown(ctx context.Context) error {
	if r.server != nil {
		return r.server.Shutdown(ctx)
	}
	return nil
}

func (r *Router) SetupRoutes() {
	v1 := r.engine.Group("")
	{

		/*
			POST /create_event — создание нового события;
			POST /update_event — обновление существующего;
			POST /delete_event — удаление;
			GET /events_for_day — получить все события на день;
			GET /events_for_week — события на неделю;
			GET /events_for_month — события на месяц.
		*/
		events := v1.Group("")
		{
			events.GET("/events_by_id/:id", r.eventController.GetEventsByUserId)
			events.POST("/create_event", r.eventController.CreateEvent)
			events.POST("/update_event", r.eventController.UpdateEvent)
			events.POST("/delete_event/:event_id", r.eventController.DeleteEvent)
			events.GET("/events_for_week", r.eventController.GetEventsForWeek)
			events.GET("/events_for_month", r.eventController.GetEventsForMonth)
			events.GET("/events_for_day", r.eventController.GetEventsForDay)
		}
	}
}

func (r *Router) Run(addr string) error {
	r.server = &http.Server{
		Addr:    addr,
		Handler: r.engine,
	}
	return r.server.ListenAndServe()
}

package router

import (
	"calendar-service/internal/transport/http/calendar"

	"github.com/gin-gonic/gin"
)

type Router struct {
	engine          *gin.Engine
	eventController *calendar.EventHandler
}

func NewRouter(eventController *calendar.EventHandler) *Router {
	r := &Router{
		engine:          gin.New(),
		eventController: eventController,
	}
	r.setupRoutes()
	return r
}

func (r *Router) Handler() *gin.Engine {
	return r.engine
}

func (r *Router) setupRoutes() {
	v1 := r.engine.Group("")
	{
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

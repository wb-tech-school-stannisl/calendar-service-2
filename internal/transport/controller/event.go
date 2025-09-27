package controller

import (
	"calendar-service/internal/domain"
	"calendar-service/internal/dto/event"
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type EventController struct {
	calendarUseCase domain.CalendarUseCase
}

func NewEventController(useCase domain.CalendarUseCase) *EventController {
	return &EventController{calendarUseCase: useCase}
}

func (h *EventController) CreateEvent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var req event.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	response, err := h.calendarUseCase.CreateEvent(ctx, &req)
	// добавить детальную обработку ошибок и сами ошибки
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (ec *EventController) GetEventsByUserId(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	iUserId, err := strconv.Atoi(userID)
	if err != nil || iUserId < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	events, err := ec.calendarUseCase.ListEventsForId(ctx, uint(iUserId))
	if err != nil {
		log.Printf("error: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": events})
}

func (ec *EventController) UpdateEvent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var req event.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	response, err := ec.calendarUseCase.UpdateEvent(ctx, &req)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка бизнес логики"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": response})
}

func (ec *EventController) DeleteEvent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	eventId := c.Param("event_id")
	if eventId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	uEventId, err := strconv.Atoi(eventId)
	if err != nil || uEventId < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := ec.calendarUseCase.DeleteEvent(ctx, uint(uEventId)); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка бизнес логики"})
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"result": "success"})
}

func (ec *EventController) GetEventsForDay(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	userID := c.Query("user_id")
	dateStr := c.Query("date")

	if userID == "" || dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and date are required"})
		return
	}

	iUserID, err := strconv.Atoi(userID)
	if err != nil || iUserID < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	events, err := ec.calendarUseCase.GetEventsForDay(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for day error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (ec *EventController) GetEventsForWeek(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	userID := c.Query("user_id")
	dateStr := c.Query("date")

	if userID == "" || dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and date are required"})
		return
	}

	iUserID, err := strconv.Atoi(userID)
	if err != nil || iUserID < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	events, err := ec.calendarUseCase.GetEventsForWeek(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for week error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (ec *EventController) GetEventsForMonth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	userID := c.Query("user_id")
	dateStr := c.Query("date")

	if userID == "" || dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and date are required"})
		return
	}

	iUserID, err := strconv.Atoi(userID)
	if err != nil || iUserID < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	events, err := ec.calendarUseCase.GetEventsForMonth(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for month error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

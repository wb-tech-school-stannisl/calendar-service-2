package calendar

import (
	calendarservice "calendar-service/internal/service/calendar"
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	calendarService *calendarservice.Service
}

func NewEventHandler(service *calendarservice.Service) *EventHandler {
	return &EventHandler{calendarService: service}
}

func (h *EventHandler) CreateEvent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var req CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	event, err := createReqToDomain(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if event.Date.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	response, err := h.calendarService.CreateEvent(ctx, event)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *EventHandler) GetEventsByUserId(c *gin.Context) {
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

	events, err := h.calendarService.ListEventsForId(ctx, uint(iUserId))
	if err != nil {
		log.Printf("error: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": events})
}

func (h *EventHandler) UpdateEvent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var req UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	event, err := updateReqToDomain(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	response, err := h.calendarService.UpdateEvent(ctx, event)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка бизнес логики"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": response})
}

func (h *EventHandler) DeleteEvent(c *gin.Context) {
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

	if err := h.calendarService.DeleteEvent(ctx, uint(uEventId)); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ошибка бизнес логики"})
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"result": "success"})
}

func (h *EventHandler) GetEventsForDay(c *gin.Context) {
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

	events, err := h.calendarService.GetEventsForDay(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for day error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (h *EventHandler) GetEventsForWeek(c *gin.Context) {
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

	events, err := h.calendarService.GetEventsForWeek(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for week error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (h *EventHandler) GetEventsForMonth(c *gin.Context) {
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

	events, err := h.calendarService.GetEventsForMonth(ctx, uint(iUserID), date)
	if err != nil {
		log.Printf("Get events for month error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

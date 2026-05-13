package calendar

import "time"

type CreateEventRequest struct {
	Title  string `json:"title" binding:"required"`
	Date   string `json:"date" binding:"required,datetime=2006-01-02"`
	UserID uint   `json:"user_id" binding:"required"`
}

type UpdateEventRequest struct {
	ID     uint   `json:"id" binding:"required"`
	Title  string `json:"title" binding:"required"`
	Date   string `json:"date" binding:"required,datetime=2006-01-02"`
	UserID uint   `json:"user_id" binding:"required"`
}

type GetEventsRequest struct {
	UserID uint      `json:"user_id" binding:"required"`
	Date   time.Time `json:"date" binding:"required"`
}

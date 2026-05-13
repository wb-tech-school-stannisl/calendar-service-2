package calendar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEventDTO(t *testing.T) {
	tests := []struct {
		name     string
		request  interface{}
		validate func(t *testing.T, req interface{})
	}{
		{
			name: "valid create request",
			request: CreateEventRequest{
				Title:  "Test Event",
				Date:   "2024-01-01",
				UserID: 1,
			},
			validate: func(t *testing.T, req interface{}) {
				r := req.(CreateEventRequest)
				assert.NotEmpty(t, r.Title)
				assert.NotEmpty(t, r.Date)
				assert.NotZero(t, r.UserID)
			},
		},
		{
			name: "valid update request",
			request: UpdateEventRequest{
				ID:    1,
				Title: "Updated Event",
				Date:  "2024-01-02",
			},
			validate: func(t *testing.T, req interface{}) {
				r := req.(UpdateEventRequest)
				assert.NotZero(t, r.ID)
				assert.NotEmpty(t, r.Title)
				assert.NotEmpty(t, r.Date)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.validate(t, tt.request)
		})
	}
}

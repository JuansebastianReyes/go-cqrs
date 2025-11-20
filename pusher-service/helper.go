package main

import "time"

type CreatedFeedMessage struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

func newCreatedFeedMessage(id, title, description string, createdAt time.Time) *CreatedFeedMessage {
	return &CreatedFeedMessage{
		ID:          id,
		Type:        "created_feed",
		Title:       title,
		Description: description,
		CreatedAt:   createdAt.Format(time.RFC3339),
	}
}

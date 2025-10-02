package services

import (
	"context"
	"test-tt/db"
	"test-tt/models"
)

type EventService struct{}

func NewEventService() *EventService {
	return &EventService{}
}

func (s *EventService) GetAllEvents(ctx context.Context) ([]models.Event, error) {

	rows, err := db.Pool.Query(ctx, "SELECT id, title, description, start_time, end_time FROM events ORDER BY start_time ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		rows.Scan(&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime)
		events = append(events, event)
	}

	return events, nil
}

func (s *EventService) GetEventById(ctx context.Context, id string) (models.Event, error) {
	return models.Event{}, nil
}

func (s *EventService) CreateEvent(ctx context.Context, event *models.Event) error {
	return nil
}
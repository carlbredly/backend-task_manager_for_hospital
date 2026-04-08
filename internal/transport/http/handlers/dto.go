package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type recurrenceDTO struct {
	Type       taskdomain.RecurrenceType `json:"type"`
	EveryDays  int                       `json:"every_days,omitempty"`
	DayOfMonth int                       `json:"day_of_month,omitempty"`
	Dates      []string                  `json:"dates,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Recurrence:  newRecurrenceDTO(task.Recurrence),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func newRecurrenceDTO(recurrence *taskdomain.Recurrence) *recurrenceDTO {
	if recurrence == nil {
		return nil
	}

	return &recurrenceDTO{
		Type:       recurrence.Type,
		EveryDays:  recurrence.EveryDays,
		DayOfMonth: recurrence.DayOfMonth,
		Dates:      recurrence.Dates,
	}
}

func (d *recurrenceDTO) toDomain() *taskdomain.Recurrence {
	if d == nil {
		return nil
	}

	return &taskdomain.Recurrence{
		Type:       d.Type,
		EveryDays:  d.EveryDays,
		DayOfMonth: d.DayOfMonth,
		Dates:      d.Dates,
	}
}

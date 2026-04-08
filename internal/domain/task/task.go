package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type RecurrenceType string

const (
	RecurrenceNone      RecurrenceType = "none"
	RecurrenceDaily     RecurrenceType = "daily"
	RecurrenceMonthly   RecurrenceType = "monthly"
	RecurrenceDates     RecurrenceType = "specific_dates"
	RecurrenceEvenDays  RecurrenceType = "even_days"
	RecurrenceOddDays   RecurrenceType = "odd_days"
)

type Recurrence struct {
	Type      RecurrenceType `json:"type"`
	EveryDays int            `json:"every_days,omitempty"`
	DayOfMonth int           `json:"day_of_month,omitempty"`
	Dates     []string       `json:"dates,omitempty"`
}

type Task struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      Status      `json:"status"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceNone, RecurrenceDaily, RecurrenceMonthly, RecurrenceDates, RecurrenceEvenDays, RecurrenceOddDays:
		return true
	default:
		return false
	}
}

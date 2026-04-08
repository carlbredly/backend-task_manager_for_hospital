package task

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, input ListInput) ([]taskdomain.Task, error) {
	tasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	if input.Date == "" {
		return tasks, nil
	}

	targetDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date, expected YYYY-MM-DD", ErrInvalidInput)
	}

	filtered := make([]taskdomain.Task, 0, len(tasks))
	for i := range tasks {
		if matchesDate(&tasks[i], targetDate) {
			filtered = append(filtered, tasks[i])
		}
	}

	return filtered, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := normalizeRecurrence(input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = recurrence

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := normalizeRecurrence(input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = recurrence

	return input, nil
}

func normalizeRecurrence(recurrence *taskdomain.Recurrence) (*taskdomain.Recurrence, error) {
	if recurrence == nil {
		return nil, nil
	}

	normalized := *recurrence
	normalized.Type = taskdomain.RecurrenceType(strings.TrimSpace(string(normalized.Type)))
	if normalized.Type == "" {
		normalized.Type = taskdomain.RecurrenceNone
	}
	if !normalized.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch normalized.Type {
	case taskdomain.RecurrenceNone:
		normalized.EveryDays = 0
		normalized.DayOfMonth = 0
		normalized.Dates = nil
	case taskdomain.RecurrenceDaily:
		if normalized.EveryDays <= 0 {
			return nil, fmt.Errorf("%w: every_days must be greater than 0 for daily recurrence", ErrInvalidInput)
		}
		normalized.DayOfMonth = 0
		normalized.Dates = nil
	case taskdomain.RecurrenceMonthly:
		if normalized.DayOfMonth < 1 || normalized.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		normalized.EveryDays = 0
		normalized.Dates = nil
	case taskdomain.RecurrenceDates:
		dates := make([]string, 0, len(normalized.Dates))
		seen := make(map[string]struct{}, len(normalized.Dates))
		for _, rawDate := range normalized.Dates {
			trimmed := strings.TrimSpace(rawDate)
			parsed, err := time.Parse("2006-01-02", trimmed)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid date in recurrence dates", ErrInvalidInput)
			}
			isoDate := parsed.Format("2006-01-02")
			if _, exists := seen[isoDate]; exists {
				continue
			}
			seen[isoDate] = struct{}{}
			dates = append(dates, isoDate)
		}
		if len(dates) == 0 {
			return nil, fmt.Errorf("%w: recurrence dates must not be empty", ErrInvalidInput)
		}
		slices.Sort(dates)
		normalized.Dates = dates
		normalized.EveryDays = 0
		normalized.DayOfMonth = 0
	case taskdomain.RecurrenceEvenDays, taskdomain.RecurrenceOddDays:
		normalized.EveryDays = 0
		normalized.DayOfMonth = 0
		normalized.Dates = nil
	default:
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	return &normalized, nil
}

func matchesDate(task *taskdomain.Task, date time.Time) bool {
	if task.Recurrence == nil || task.Recurrence.Type == taskdomain.RecurrenceNone {
		return true
	}

	switch task.Recurrence.Type {
	case taskdomain.RecurrenceDaily:
		if task.Recurrence.EveryDays <= 0 {
			return false
		}
		start := task.CreatedAt.UTC().Truncate(24 * time.Hour)
		target := date.UTC().Truncate(24 * time.Hour)
		if target.Before(start) {
			return false
		}
		days := int(target.Sub(start).Hours() / 24)
		return days%task.Recurrence.EveryDays == 0
	case taskdomain.RecurrenceMonthly:
		return date.Day() == task.Recurrence.DayOfMonth
	case taskdomain.RecurrenceDates:
		isoDate := date.Format("2006-01-02")
		for _, allowed := range task.Recurrence.Dates {
			if allowed == isoDate {
				return true
			}
		}
		return false
	case taskdomain.RecurrenceEvenDays:
		return date.Day()%2 == 0
	case taskdomain.RecurrenceOddDays:
		return date.Day()%2 == 1
	default:
		return false
	}
}

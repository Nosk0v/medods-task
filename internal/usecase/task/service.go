package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const generationDays = 90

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
	normalized, err := validateCreateInput(input, s.now())
	if err != nil {
		return nil, err
	}

	if normalized.Recurrence == nil {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: normalized.ScheduledAt,
			CreatedAt:   normalized.Now,
			UpdatedAt:   normalized.Now,
		}

		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}

		return created, nil
	}

	occurrences, err := buildOccurrences(*normalized.Recurrence, normalized.ScheduledAt)
	if err != nil {
		return nil, err
	}

	var created *taskdomain.Task
	for _, scheduledAt := range occurrences {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: scheduledAt,
			CreatedAt:   normalized.Now,
			UpdatedAt:   normalized.Now,
		}

		createdTask, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}

		if created == nil {
			created = createdTask
		}
		if scheduledAt.Equal(normalized.ScheduledAt) {
			created = createdTask
		}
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
		ScheduledAt: normalized.ScheduledAt,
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

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

type normalizedCreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt time.Time
	Recurrence  *RecurrenceInput
	Now         time.Time
}

func validateCreateInput(input CreateInput, now time.Time) (normalizedCreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return normalizedCreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return normalizedCreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	scheduledAt := now
	if input.ScheduledAt != nil && !input.ScheduledAt.IsZero() {
		scheduledAt = *input.ScheduledAt
	}

	recurrence := normalizeRecurrenceInput(input.Recurrence)

	return normalizedCreateInput{
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		ScheduledAt: scheduledAt,
		Recurrence:  recurrence,
		Now:         now,
	}, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.ScheduledAt.IsZero() {
		return UpdateInput{}, fmt.Errorf("%w: scheduled_at is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func normalizeRecurrenceInput(input *RecurrenceInput) *RecurrenceInput {
	if input == nil {
		return nil
	}

	recurrenceType := strings.TrimSpace(strings.ToLower(input.Type))
	if recurrenceType == "" {
		return nil
	}

	return &RecurrenceInput{
		Type:         recurrenceType,
		IntervalDays: input.IntervalDays,
		DayOfMonth:   input.DayOfMonth,
		Dates:        input.Dates,
	}
}

func buildOccurrences(recurrence RecurrenceInput, scheduledAt time.Time) ([]time.Time, error) {
	end := scheduledAt.AddDate(0, 0, generationDays)
	loc := scheduledAt.Location()

	switch recurrence.Type {
	case RecurrenceDaily:
		interval := 1
		if recurrence.IntervalDays != nil {
			interval = *recurrence.IntervalDays
		}
		if interval <= 0 {
			return nil, fmt.Errorf("%w: interval_days must be positive", ErrInvalidInput)
		}

		occurrences := make([]time.Time, 0)
		for cursor := scheduledAt; !cursor.After(end); cursor = cursor.AddDate(0, 0, interval) {
			occurrences = append(occurrences, cursor)
		}

		return occurrences, nil
	case RecurrenceMonthlyDay:
		if recurrence.DayOfMonth == nil {
			return nil, fmt.Errorf("%w: day_of_month is required", ErrInvalidInput)
		}
		day := *recurrence.DayOfMonth
		if day < 1 || day > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		if scheduledAt.Day() != day {
			return nil, fmt.Errorf("%w: scheduled_at day must match day_of_month", ErrInvalidInput)
		}

		occurrences := make([]time.Time, 0)
		cursor := time.Date(scheduledAt.Year(), scheduledAt.Month(), 1, 0, 0, 0, 0, loc)
		for !cursor.After(end) {
			candidate := time.Date(cursor.Year(), cursor.Month(), day, scheduledAt.Hour(), scheduledAt.Minute(), scheduledAt.Second(), scheduledAt.Nanosecond(), loc)
			if candidate.Month() == cursor.Month() && !candidate.Before(scheduledAt) && !candidate.After(end) {
				occurrences = append(occurrences, candidate)
			}
			cursor = cursor.AddDate(0, 1, 0)
		}

		if len(occurrences) == 0 {
			return nil, fmt.Errorf("%w: no occurrences in range", ErrInvalidInput)
		}

		return occurrences, nil
	case RecurrenceEvenDays, RecurrenceOddDays:
		if recurrence.Type == RecurrenceEvenDays && scheduledAt.Day()%2 != 0 {
			return nil, fmt.Errorf("%w: scheduled_at must be on an even day", ErrInvalidInput)
		}
		if recurrence.Type == RecurrenceOddDays && scheduledAt.Day()%2 == 0 {
			return nil, fmt.Errorf("%w: scheduled_at must be on an odd day", ErrInvalidInput)
		}

		occurrences := make([]time.Time, 0)
		cursor := dateOnly(scheduledAt)
		endDate := dateOnly(end)
		for !cursor.After(endDate) {
			day := cursor.Day()
			if recurrence.Type == RecurrenceEvenDays && day%2 == 0 || recurrence.Type == RecurrenceOddDays && day%2 != 0 {
				scheduled := time.Date(cursor.Year(), cursor.Month(), cursor.Day(), scheduledAt.Hour(), scheduledAt.Minute(), scheduledAt.Second(), scheduledAt.Nanosecond(), loc)
				if !scheduled.Before(scheduledAt) && !scheduled.After(end) {
					occurrences = append(occurrences, scheduled)
				}
			}
			cursor = cursor.AddDate(0, 0, 1)
		}

		return occurrences, nil
	case RecurrenceSpecificDates:
		if len(recurrence.Dates) == 0 {
			return nil, fmt.Errorf("%w: dates are required", ErrInvalidInput)
		}

		normalizedDates, err := normalizeSpecificDates(recurrence.Dates)
		if err != nil {
			return nil, err
		}

		scheduledDate := scheduledAt.Format("2006-01-02")
		if !containsString(normalizedDates, scheduledDate) {
			normalizedDates = append(normalizedDates, scheduledDate)
		}

		occurrences := make([]time.Time, 0)
		for _, raw := range normalizedDates {
			parsed, err := time.Parse("2006-01-02", raw)
			if err != nil {
				continue
			}
			candidate := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), scheduledAt.Hour(), scheduledAt.Minute(), scheduledAt.Second(), scheduledAt.Nanosecond(), loc)
			if candidate.Before(scheduledAt) || candidate.After(end) {
				continue
			}
			occurrences = append(occurrences, candidate)
		}

		sort.Slice(occurrences, func(i, j int) bool {
			return occurrences[i].Before(occurrences[j])
		})

		if len(occurrences) == 0 {
			return nil, fmt.Errorf("%w: no occurrences in range", ErrInvalidInput)
		}

		return occurrences, nil
	default:
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
}

func normalizeSpecificDates(values []string) ([]string, error) {
	set := make(map[string]struct{}, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}

		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid date %q", ErrInvalidInput, value)
		}

		set[parsed.Format("2006-01-02")] = struct{}{}
	}

	if len(set) == 0 {
		return nil, fmt.Errorf("%w: dates are required", ErrInvalidInput)
	}

	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}

	sort.Strings(result)
	return result, nil
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}

func containsString(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}

	return false
}

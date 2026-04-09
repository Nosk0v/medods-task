package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt *time.Time        `json:"scheduled_at"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type recurrenceDTO struct {
	Type         string   `json:"type"`
	IntervalDays *int     `json:"interval_days,omitempty"`
	DayOfMonth   *int     `json:"day_of_month,omitempty"`
	Dates        []string `json:"dates,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func toRecurrenceInput(dto *recurrenceDTO) *taskusecase.RecurrenceInput {
	if dto == nil {
		return nil
	}

	return &taskusecase.RecurrenceInput{
		Type:         dto.Type,
		IntervalDays: dto.IntervalDays,
		DayOfMonth:   dto.DayOfMonth,
		Dates:        dto.Dates,
	}
}

package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/egocucumber/task-tracker/internal/model"
	"github.com/egocucumber/task-tracker/internal/storage"
)

var ErrNotFound = storage.ErrNotFound

type TaskStore interface {
	CreateTask(ctx context.Context, userID int64, input model.CreateTaskInput) (model.Task, error)
	ListTasks(ctx context.Context, userID int64, filters model.TaskFilters) ([]model.Task, error)
	GetTask(ctx context.Context, id, userID int64) (model.Task, error)
	UpdateTask(ctx context.Context, id, userID int64, input model.UpdateTaskInput) (model.Task, error)
	DeleteTask(ctx context.Context, id, userID int64) error
}

type TaskService interface {
	Create(ctx context.Context, userID int64, input model.CreateTaskInput) (model.Task, error)
	List(ctx context.Context, userID int64, filters model.TaskFilters) ([]model.Task, error)
	GetByID(ctx context.Context, userID, taskID int64) (model.Task, error)
	Update(ctx context.Context, userID, taskID int64, input model.UpdateTaskInput) (model.Task, error)
	Delete(ctx context.Context, userID, taskID int64) error
}

type taskService struct {
	tasks TaskStore
}

func NewTask(tasks TaskStore) TaskService {
	return &taskService{tasks: tasks}
}

func (s *taskService) Create(ctx context.Context, userID int64, input model.CreateTaskInput) (model.Task, error) {
	if input.Status != "" && !input.Status.Valid() {
		return model.Task{}, fmt.Errorf("invalid status %q", input.Status)
	}
	if input.Priority != "" && !input.Priority.Valid() {
		return model.Task{}, fmt.Errorf("invalid priority %q", input.Priority)
	}
	return s.tasks.CreateTask(ctx, userID, input)
}

func (s *taskService) List(ctx context.Context, userID int64, filters model.TaskFilters) ([]model.Task, error) {
	return s.tasks.ListTasks(ctx, userID, filters)
}

func (s *taskService) GetByID(ctx context.Context, userID, taskID int64) (model.Task, error) {
	t, err := s.tasks.GetTask(ctx, taskID, userID)
	if errors.Is(err, storage.ErrNotFound) {
		return model.Task{}, ErrNotFound
	}
	return t, err
}

func (s *taskService) Update(ctx context.Context, userID, taskID int64, input model.UpdateTaskInput) (model.Task, error) {
	if input.Status != nil && !input.Status.Valid() {
		return model.Task{}, fmt.Errorf("invalid status %q", *input.Status)
	}
	if input.Priority != nil && !input.Priority.Valid() {
		return model.Task{}, fmt.Errorf("invalid priority %q", *input.Priority)
	}
	t, err := s.tasks.UpdateTask(ctx, taskID, userID, input)
	if errors.Is(err, storage.ErrNotFound) {
		return model.Task{}, ErrNotFound
	}
	return t, err
}

func (s *taskService) Delete(ctx context.Context, userID, taskID int64) error {
	err := s.tasks.DeleteTask(ctx, taskID, userID)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

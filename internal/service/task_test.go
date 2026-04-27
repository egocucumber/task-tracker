package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egocucumber/task-tracker/internal/model"
	"github.com/egocucumber/task-tracker/internal/storage"
)

type stubTaskStore struct {
	tasks  map[int64]model.Task
	nextID int64
}

func newStubTaskStore() *stubTaskStore {
	return &stubTaskStore{tasks: make(map[int64]model.Task), nextID: 1}
}

func (s *stubTaskStore) CreateTask(_ context.Context, userID int64, in model.CreateTaskInput) (model.Task, error) {
	status := in.Status
	if status == "" {
		status = model.StatusTodo
	}
	priority := in.Priority
	if priority == "" {
		priority = model.PriorityMedium
	}
	t := model.Task{
		ID: s.nextID, UserID: userID,
		Title: in.Title, Description: in.Description,
		Status: status, Priority: priority, DueAt: in.DueAt,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	s.tasks[s.nextID] = t
	s.nextID++
	return t, nil
}

func (s *stubTaskStore) ListTasks(_ context.Context, userID int64, f model.TaskFilters) ([]model.Task, error) {
	var out []model.Task
	for _, t := range s.tasks {
		if t.UserID != userID {
			continue
		}
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		if f.Priority != "" && t.Priority != f.Priority {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *stubTaskStore) GetTask(_ context.Context, id, userID int64) (model.Task, error) {
	t, ok := s.tasks[id]
	if !ok || t.UserID != userID {
		return model.Task{}, storage.ErrNotFound
	}
	return t, nil
}

func (s *stubTaskStore) UpdateTask(_ context.Context, id, userID int64, in model.UpdateTaskInput) (model.Task, error) {
	t, ok := s.tasks[id]
	if !ok || t.UserID != userID {
		return model.Task{}, storage.ErrNotFound
	}
	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.Description != nil {
		t.Description = *in.Description
	}
	if in.Status != nil {
		t.Status = *in.Status
	}
	if in.Priority != nil {
		t.Priority = *in.Priority
	}
	if in.DueAt != nil {
		t.DueAt = in.DueAt
	}
	t.UpdatedAt = time.Now()
	s.tasks[id] = t
	return t, nil
}

func (s *stubTaskStore) DeleteTask(_ context.Context, id, userID int64) error {
	t, ok := s.tasks[id]
	if !ok || t.UserID != userID {
		return storage.ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}

func newTaskSvc() (TaskService, *stubTaskStore) {
	store := newStubTaskStore()
	return NewTask(store), store
}

func TestTaskCreate_DefaultsApplied(t *testing.T) {
	svc, _ := newTaskSvc()

	task, err := svc.Create(context.Background(), 1, model.CreateTaskInput{Title: "Buy milk"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != model.StatusTodo {
		t.Errorf("status: got %q, want %q", task.Status, model.StatusTodo)
	}
	if task.Priority != model.PriorityMedium {
		t.Errorf("priority: got %q, want %q", task.Priority, model.PriorityMedium)
	}
}

func TestTaskCreate_InvalidStatus(t *testing.T) {
	svc, _ := newTaskSvc()

	_, err := svc.Create(context.Background(), 1, model.CreateTaskInput{Title: "Task", Status: "invalid"})
	if err == nil {
		t.Fatal("expected error for invalid status")
	}
}

func TestTaskCreate_InvalidPriority(t *testing.T) {
	svc, _ := newTaskSvc()

	_, err := svc.Create(context.Background(), 1, model.CreateTaskInput{Title: "Task", Priority: "urgent"})
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
}

func TestTaskList_FilterByStatus(t *testing.T) {
	svc, _ := newTaskSvc()
	ctx := context.Background()

	svc.Create(ctx, 1, model.CreateTaskInput{Title: "Todo", Status: model.StatusTodo})
	svc.Create(ctx, 1, model.CreateTaskInput{Title: "Done", Status: model.StatusDone})

	tasks, err := svc.List(ctx, 1, model.TaskFilters{Status: model.StatusTodo})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Todo" {
		t.Errorf("expected 1 todo task, got %d", len(tasks))
	}
}

func TestTaskList_IsolatedByUser(t *testing.T) {
	svc, _ := newTaskSvc()
	ctx := context.Background()

	svc.Create(ctx, 1, model.CreateTaskInput{Title: "User1 task"})
	svc.Create(ctx, 2, model.CreateTaskInput{Title: "User2 task"})

	tasks, _ := svc.List(ctx, 1, model.TaskFilters{})
	if len(tasks) != 1 {
		t.Errorf("user 1 should see 1 task, got %d", len(tasks))
	}
}

func TestTaskGetByID_NotOwner(t *testing.T) {
	svc, _ := newTaskSvc()
	ctx := context.Background()

	task, _ := svc.Create(ctx, 1, model.CreateTaskInput{Title: "Task"})

	_, err := svc.GetByID(ctx, 2, task.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestTaskUpdate_PartialFields(t *testing.T) {
	svc, _ := newTaskSvc()
	ctx := context.Background()

	task, _ := svc.Create(ctx, 1, model.CreateTaskInput{Title: "Old", Priority: model.PriorityLow})

	newTitle := "New"
	newStatus := model.StatusDone
	updated, err := svc.Update(ctx, 1, task.ID, model.UpdateTaskInput{
		Title:  &newTitle,
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "New" {
		t.Errorf("title: got %q", updated.Title)
	}
	if updated.Status != model.StatusDone {
		t.Errorf("status: got %q", updated.Status)
	}
	// Priority was not provided — should remain unchanged
	if updated.Priority != model.PriorityLow {
		t.Errorf("priority should be unchanged, got %q", updated.Priority)
	}
}

func TestTaskDelete_OK(t *testing.T) {
	svc, store := newTaskSvc()
	ctx := context.Background()

	task, _ := svc.Create(ctx, 1, model.CreateTaskInput{Title: "Task"})

	if err := svc.Delete(ctx, 1, task.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, exists := store.tasks[task.ID]; exists {
		t.Error("task should be deleted from store")
	}
}

func TestTaskDelete_NotOwner(t *testing.T) {
	svc, _ := newTaskSvc()
	ctx := context.Background()

	task, _ := svc.Create(ctx, 1, model.CreateTaskInput{Title: "Task"})

	err := svc.Delete(ctx, 2, task.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

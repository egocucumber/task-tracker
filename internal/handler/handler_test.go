package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/egocucumber/task-tracker/internal/handler"
	"github.com/egocucumber/task-tracker/internal/model"
	"github.com/egocucumber/task-tracker/internal/service"
)

const testSecret = "test-jwt-secret"

type stubAuth struct {
	token string
	err   error
}

func (s *stubAuth) Register(_ context.Context, _, _ string) (string, error) { return s.token, s.err }
func (s *stubAuth) Login(_ context.Context, _, _ string) (string, error)    { return s.token, s.err }

type stubTasks struct {
	list []model.Task
	task model.Task
	err  error
}

func (s *stubTasks) Create(_ context.Context, _ int64, in model.CreateTaskInput) (model.Task, error) {
	return model.Task{ID: 1, Title: in.Title, Status: model.StatusTodo, Priority: model.PriorityMedium}, s.err
}
func (s *stubTasks) List(_ context.Context, _ int64, _ model.TaskFilters) ([]model.Task, error) {
	return s.list, s.err
}
func (s *stubTasks) GetByID(_ context.Context, _, _ int64) (model.Task, error) {
	return s.task, s.err
}
func (s *stubTasks) Update(_ context.Context, _, _ int64, _ model.UpdateTaskInput) (model.Task, error) {
	return s.task, s.err
}
func (s *stubTasks) Delete(_ context.Context, _, _ int64) error { return s.err }

func newRouter(auth service.AuthService, tasks service.TaskService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.New(auth, tasks, testSecret)
	r := gin.New()
	h.Register(r)
	return r
}

func validToken(t *testing.T) string {
	t.Helper()
	claims := service.Claims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func jsonBody(t *testing.T, v any) *bytes.Reader {
	t.Helper()
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

func do(r *gin.Engine, method, path string, body *bytes.Reader, token string) *httptest.ResponseRecorder {
	if body == nil {
		body = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRegister_Created(t *testing.T) {
	r := newRouter(&stubAuth{token: "tok"}, &stubTasks{})
	w := do(r, http.MethodPost, "/auth/register",
		jsonBody(t, map[string]string{"email": "u@example.com", "password": "password123"}), "")

	if w.Code != http.StatusCreated {
		t.Errorf("status: got %d — %s", w.Code, w.Body)
	}
}

func TestRegister_BadEmail(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodPost, "/auth/register",
		jsonBody(t, map[string]string{"email": "notanemail", "password": "password123"}), "")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestRegister_ShortPassword(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodPost, "/auth/register",
		jsonBody(t, map[string]string{"email": "u@example.com", "password": "short"}), "")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestLogin_OK(t *testing.T) {
	r := newRouter(&stubAuth{token: "tok456"}, &stubTasks{})
	w := do(r, http.MethodPost, "/auth/login",
		jsonBody(t, map[string]string{"email": "u@example.com", "password": "password123"}), "")

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d", w.Code)
	}
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["token"] != "tok456" {
		t.Errorf("token: got %q", resp["token"])
	}
}

func TestLogin_InvalidCreds(t *testing.T) {
	r := newRouter(&stubAuth{err: service.ErrInvalidCreds}, &stubTasks{})
	w := do(r, http.MethodPost, "/auth/login",
		jsonBody(t, map[string]string{"email": "u@example.com", "password": "password123"}), "")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", w.Code)
	}
}

// ── tasks ─────────────────────────────────────────────────────────────────────

func TestCreateTask_Created(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodPost, "/tasks",
		jsonBody(t, map[string]string{"title": "Buy milk"}), validToken(t))

	if w.Code != http.StatusCreated {
		t.Errorf("status: got %d — %s", w.Code, w.Body)
	}
	var task model.Task
	json.Unmarshal(w.Body.Bytes(), &task)
	if task.Title != "Buy milk" {
		t.Errorf("title: got %q", task.Title)
	}
}

func TestCreateTask_NoAuth(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodPost, "/tasks", jsonBody(t, map[string]string{"title": "Task"}), "")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestCreateTask_MissingTitle(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodPost, "/tasks",
		jsonBody(t, map[string]string{}), validToken(t))

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestListTasks_OK(t *testing.T) {
	tasks := []model.Task{
		{ID: 1, Title: "Task 1", Status: model.StatusTodo},
		{ID: 2, Title: "Task 2", Status: model.StatusDone},
	}
	r := newRouter(&stubAuth{}, &stubTasks{list: tasks})
	w := do(r, http.MethodGet, "/tasks", nil, validToken(t))

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d", w.Code)
	}
	var resp []model.Task
	json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(resp))
	}
}

func TestGetTask_NotFound(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{err: service.ErrNotFound})
	w := do(r, http.MethodGet, "/tasks/1", nil, validToken(t))

	if w.Code != http.StatusNotFound {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestGetTask_InvalidID(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodGet, "/tasks/abc", nil, validToken(t))

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", w.Code)
	}
}

func TestDeleteTask_NoContent(t *testing.T) {
	r := newRouter(&stubAuth{}, &stubTasks{})
	w := do(r, http.MethodDelete, "/tasks/1", nil, validToken(t))

	if w.Code != http.StatusNoContent {
		t.Errorf("status: got %d", w.Code)
	}
}

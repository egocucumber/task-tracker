package handler

import (
	"github.com/egocucumber/task-tracker/internal/middleware"
	"github.com/egocucumber/task-tracker/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	auth      service.AuthService
	tasks     service.TaskService
	jwtSecret string
}

func New(auth service.AuthService, tasks service.TaskService, jwtSecret string) *Handler {
	return &Handler{auth: auth, tasks: tasks, jwtSecret: jwtSecret}
}

func (h *Handler) Register(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.POST("/register", h.register)
		auth.POST("/login", h.login)
	}

	tasks := r.Group("/tasks", middleware.JWT(h.jwtSecret))
	{
		tasks.POST("", h.createTask)
		tasks.GET("", h.listTasks)
		tasks.GET("/:id", h.getTask)
		tasks.PATCH("/:id", h.updateTask)
		tasks.DELETE("/:id", h.deleteTask)
	}
}

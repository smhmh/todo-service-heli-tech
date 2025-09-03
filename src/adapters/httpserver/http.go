package httpserver

import (
	"net/http"
	"time"

	"todo-service/ports"

	"github.com/gin-gonic/gin"
)

// Adapter implements a Gin-based HTTP inbound adapter for the TodoApp.
type Adapter struct{ app ports.TodoApp }

func New(app ports.TodoApp) *Adapter { return &Adapter{app: app} }

type createTodoRequest struct {
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
}

// Router returns a configured gin.Engine with routes registered.
func (h *Adapter) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/todos", h.handleCreateTodo)
	return r
}

func (h *Adapter) handleCreateTodo(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "invalid json")
		return
	}
	cmd := ports.CreateTodoCmd{Description: req.Description, DueDate: req.DueDate}
	t, err := h.app.CreateTodo(c.Request.Context(), cmd)
	if err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id":          t.ID,
		"description": t.Description,
		"due_date":    t.DueDate,
	})
}

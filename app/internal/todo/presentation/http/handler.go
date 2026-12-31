package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/kariyana/study-app/app/internal/todo/application"
	"github.com/kariyana/study-app/app/internal/todo/domain"
)

type Handler struct {
	createTodoUseCase *application.CreateTodoUseCase
	getTodoUseCase    *application.GetTodoUseCase
	listTodosUseCase  *application.ListTodosUseCase
}

func NewHandler(
	createTodoUseCase *application.CreateTodoUseCase,
	getTodoUseCase *application.GetTodoUseCase,
	listTodosUseCase *application.ListTodosUseCase,
) *Handler {
	return &Handler{
		createTodoUseCase: createTodoUseCase,
		getTodoUseCase:    getTodoUseCase,
		listTodosUseCase:  listTodosUseCase,
	}
}

// Create: TODO新規作成
func (h *Handler) Create(c *gin.Context) {
	var request CreateTodoRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "リクエストが不正です",
		})
		return
	}

	todo, err := h.createTodoUseCase.Execute(
		c.Request.Context(),
		request.Title,
	)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyTitle) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "タイトルを入力してください",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "TODOの作成に失敗しました",
		})
		return
	}

	response := NewTodoResponse(todo)

	c.Header(
		"Location",
		"/api/v1/todos/"+strconv.FormatUint(todo.ID, 10),
	)

	c.JSON(http.StatusCreated, response)
}

// Get: TODO詳細取得
func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "IDが不正です",
		})
		return
	}

	todo, err := h.getTodoUseCase.Execute(
		c.Request.Context(),
		id,
	)
	if err != nil {
		if errors.Is(err, domain.ErrTodoNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "TODOが見つかりません",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "TODOの取得に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, NewTodoResponse(todo))
}

// List: TODO一覧取得
func (h *Handler) List(c *gin.Context) {
	todos, err := h.listTodosUseCase.Execute(
		c.Request.Context(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "TODO一覧の取得に失敗しました",
		})
		return
	}

	responses := make([]TodoResponse, 0, len(todos))

	for _, todo := range todos {
		responses = append(responses, NewTodoResponse(todo))
	}

	c.JSON(http.StatusOK, TodoListResponse{
		Todos: responses,
	})
}

// TODO更新
func (h *Handler) Update(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":      c.Param("id"),
		"message": "TODOを更新しました（仮）",
	})
}

// TODO削除
func (h *Handler) Delete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":      c.Param("id"),
		"message": "TODOを削除しました（仮）",
	})
}

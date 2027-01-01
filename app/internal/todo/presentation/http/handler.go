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
	getTodoUseCase    *application.GetTodoUseCase
	listTodosUseCase  *application.ListTodosUseCase
	createTodoUseCase *application.CreateTodoUseCase
	updateTodoUseCase *application.UpdateTodoUseCase
	completeTodoUseCase *application.CompleteTodoUseCase
	deleteTodoUseCase *application.DeleteTodoUseCase
}

func NewHandler(
	getTodoUseCase *application.GetTodoUseCase,
	listTodosUseCase *application.ListTodosUseCase,
	createTodoUseCase *application.CreateTodoUseCase,
	updateTodoUseCase *application.UpdateTodoUseCase,
	completeTodoUseCase *application.CompleteTodoUseCase,
	deleteTodoUseCase *application.DeleteTodoUseCase,
) *Handler {
	return &Handler{
		getTodoUseCase:    getTodoUseCase,
		listTodosUseCase:  listTodosUseCase,
		createTodoUseCase: createTodoUseCase,
		updateTodoUseCase: updateTodoUseCase,
		completeTodoUseCase: completeTodoUseCase,
		deleteTodoUseCase: deleteTodoUseCase,
	}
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

// TODO更新
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDが不正です"})
		return
	}

	var request UpdateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "リクエストが不正です"})
		return
	}

	todo, err := h.updateTodoUseCase.Execute(c.Request.Context(), id, request.Title)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTodoNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "TODOが見つかりません"})
		case errors.Is(err, domain.ErrEmptyTitle):
			c.JSON(http.StatusBadRequest, gin.H{"error": "タイトルを入力してください"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新に失敗しました"})
		}
		return
	}

	c.JSON(http.StatusOK, NewTodoResponse(todo))
}

// TODO完了
func (h *Handler) Complete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDが不正です"})
		return
	}

	todo, err := h.completeTodoUseCase.Execute(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTodoNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "TODOが見つかりません"})
		case errors.Is(err, domain.ErrAlreadyCompleted):
			c.JSON(http.StatusConflict, gin.H{"error": "すでに完了しています"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "完了処理に失敗しました"})
		}
		return
	}

	c.JSON(http.StatusOK, NewTodoResponse(todo))
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDが不正です"})
		return
	}

	if err := h.deleteTodoUseCase.Execute(c.Request.Context(), id); err != nil {
		if errors.Is(err, domain.ErrTodoNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "TODOが見つかりません"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "削除に失敗しました"})
		return
	}

	c.Status(http.StatusNoContent)
}

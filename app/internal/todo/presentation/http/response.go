package http

import "github.com/kariyana/study-app/app/internal/todo/domain"

type TodoResponse struct {
	ID        uint64 `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoListResponse struct {
	Todos []TodoResponse `json:"todos"`
}

func NewTodoResponse(todo *domain.Todo) TodoResponse {
	return TodoResponse{
		ID:        todo.ID,
		Title:     todo.Title,
		Completed: todo.Completed,
	}
}

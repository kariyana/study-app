package http

type CreateTodoRequest struct {
	Title string `json:"title" binding:"required"`
}

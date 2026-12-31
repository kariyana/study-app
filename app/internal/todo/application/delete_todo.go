package application

import (
    "context"

    "github.com/kariyana/study-app/app/internal/todo/domain"
)

type DeleteTodoUseCase struct {
    todoRepository domain.TodoRepository
}

func NewDeleteTodoUseCase(
    todoRepository domain.TodoRepository,
) *DeleteTodoUseCase {
    return &DeleteTodoUseCase{
        todoRepository: todoRepository,
    }
}

func (uc *DeleteTodoUseCase) Execute(
    ctx context.Context,
    id uint64,
) error {
    return uc.todoRepository.Delete(ctx, id)
}
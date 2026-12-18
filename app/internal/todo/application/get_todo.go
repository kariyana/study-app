package application

import (
    "context"

    "github.com/kariyana/study-app/app/internal/todo/domain"
)

type GetTodoUseCase struct {
    todoRepository domain.TodoRepository
}

func NewGetTodoUseCase(
    todoRepository domain.TodoRepository,
) *GetTodoUseCase {
    return &GetTodoUseCase{
        todoRepository: todoRepository,
    }
}

func (uc *GetTodoUseCase) Execute(
    ctx context.Context,
    id uint64,
) (*domain.Todo, error) {

    todo, err := uc.todoRepository.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if todo == nil {
        return nil, domain.ErrTodoNotFound
    }

    return todo, nil
}
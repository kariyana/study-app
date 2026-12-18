package application

import (
    "context"

    "github.com/kariyana/study-app/app/internal/todo/domain"
)

type ListTodosUseCase struct {
    todoRepository domain.TodoRepository
}

func NewListTodosUseCase(
    todoRepository domain.TodoRepository,
) *ListTodosUseCase {
    return &ListTodosUseCase{
        todoRepository: todoRepository,
    }
}

func (uc *ListTodosUseCase) Execute(
    ctx context.Context,
) ([]*domain.Todo, error) {

    todos, err := uc.todoRepository.FindAll(ctx)
    if err != nil {
        return nil, err
    }

    if todos == nil {
        return []*domain.Todo{}, nil
    }

    return todos, nil
}
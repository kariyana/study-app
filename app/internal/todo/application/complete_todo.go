package application

import (
	"context"

	"github.com/kariyana/study-app/app/internal/todo/domain"
)

type CompleteTodoUseCase struct {
	todoRepository domain.TodoRepository
}

func NewCompleteTodoUseCase(
	todoRepository domain.TodoRepository,
) *CompleteTodoUseCase {
	return &CompleteTodoUseCase{
		todoRepository: todoRepository,
	}
}

func (uc *CompleteTodoUseCase) Execute(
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

	if err := todo.Complete(); err != nil {
		return nil, err
	}

	if err := uc.todoRepository.Save(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}
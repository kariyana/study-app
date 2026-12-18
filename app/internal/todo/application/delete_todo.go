package application

import (
	"context"

	"github.com/kariyana/study-app/app/internal/todo/domain"

)

type DeleteTodoUseCase struct {
	todoRepository domain.TodoRepository
}

func NewDeleteTodoUseCase(todoRepository domain.TodoRepository) *DeleteTodoUseCase {
	return &DeleteTodoUseCase{
		todoRepository: todoRepository,
	}
}

func (uc *DeleteTodoUseCase) Execute(ctx context.Context, id uint64) error {
	todo, err := uc.todoRepository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := uc.todoRepository.Delete(ctx, todo); err != nil {
		return err
	}
	return nil
}
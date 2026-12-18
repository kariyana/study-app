package application

import (
	"context"

	"github.com/kariyana/study-app/app/internal/todo/domain"

)

// TODO作成ユースケース
type CreateTodoUseCase struct {
	todoRepository domain.TodoRepository
}

// NewCreateTodoUseCase は CreateTodoUseCase のコンストラクタです。
func NewCreateTodoUseCase(todoRepository domain.TodoRepository) *CreateTodoUseCase {
	return &CreateTodoUseCase{
		todoRepository: todoRepository,
	}
}

func (uc *CreateTodoUseCase) Execute(ctx context.Context, title string, description string) (*domain.Todo, error) {
	todo, err := domain.NewTodo(title, description)
	if err != nil {
		return nil, err
	}

	if err := uc.todoRepository.Save(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}

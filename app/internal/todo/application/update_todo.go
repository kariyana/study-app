package application

import (
    "context"

    "github.com/kariyana/study-app/app/internal/todo/domain"
)

type UpdateTodoUseCase struct {
    todoRepository domain.TodoRepository
}

func NewUpdateTodoUseCase(
    todoRepository domain.TodoRepository,
) *UpdateTodoUseCase {
    return &UpdateTodoUseCase{
        todoRepository: todoRepository,
    }
}

func (uc *UpdateTodoUseCase) Execute(
    ctx context.Context,
    id uint64,
    title string,
) (*domain.Todo, error) {

    // ① 更新対象のTODOを取得
    todo, err := uc.todoRepository.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if todo == nil {
        return nil, domain.ErrTodoNotFound
    }

    // ② Domainのメソッドでタイトル変更
    if err := todo.ReTitle(title); err != nil {
        return nil, err
    }

    // ③ Repositoryで変更を保存
    if err := uc.todoRepository.Save(ctx, todo); err != nil {
        return nil, err
    }

    // ④ 更新したTODOを返す
    return todo, nil
}

package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kariyana/study-app/app/internal/todo/domain"
)

// TodoRepositoryはMySQLを使ったRepositoryの実装
type TodoRepository struct {
	db *sql.DB
}

// NewTodoRepositoryはDB接続を受け取ってRepositoryを生成する
func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{
		db: db,
	}
}

// Domainで定義したRepositoryインターフェースを実装していることを確認
var _ domain.TodoRepository = (*TodoRepository)(nil)

// SaveはTODOの新規作成または更新を行う
func (r *TodoRepository) Save(
	ctx context.Context,
	todo *domain.Todo,
) error {

	if todo == nil {
		return errors.New("todo must not be nil")
	}

	// IDが0の場合は新規作成
	if todo.ID == 0 {
		query := `
			INSERT INTO todos (title, completed)
			VALUES (?, ?)
		`

		result, err := r.db.ExecContext(
			ctx,
			query,
			todo.Title,
			todo.Completed,
		)
		if err != nil {
			return fmt.Errorf("failed to insert todo: %w", err)
		}

		// MySQLが自動生成したIDを取得
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get inserted todo ID: %w", err)
		}

		todo.ID = uint64(id)

		return nil
	}

	// IDがある場合は更新
	query := `
		UPDATE todos
		SET title = ?, completed = ?
		WHERE id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		todo.Title,
		todo.Completed,
		todo.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}

	// 更新された行数を確認
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

// FindByIDは指定したIDのTODOを取得する
func (r *TodoRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*domain.Todo, error) {

	query := `
		SELECT id, title, completed
		FROM todos
		WHERE id = ?
	`

	var todo domain.Todo

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTodoNotFound
		}

		return nil, fmt.Errorf("failed to find todo: %w", err)
	}

	return &todo, nil
}

// FindAllはすべてのTODOを取得する
func (r *TodoRepository) FindAll(
	ctx context.Context,
) ([]*domain.Todo, error) {

	query := `
		SELECT id, title, completed
		FROM todos
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query todos: %w", err)
	}
	defer rows.Close()

	todos := make([]*domain.Todo, 0)

	for rows.Next() {
		var todo domain.Todo

		if err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
		); err != nil {
			return nil, fmt.Errorf("failed to scan todo: %w", err)
		}

		todos = append(todos, &todo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate todos: %w", err)
	}

	return todos, nil
}

// Deleteは指定したIDのTODOを削除する
func (r *TodoRepository) Delete(
	ctx context.Context,
	id uint64,
) error {

	query := `
		DELETE FROM todos
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

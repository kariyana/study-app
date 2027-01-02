package domain

import (
	"context"
)

type TodoRepository interface {
	// Save saves a todo in the repository.
	Save(ctx context.Context, todo *Todo) error

	FindByID(ctx context.Context, id uint64) (*Todo, error)

	FindAll(ctx context.Context) ([]*Todo, error)

	Delete(ctx context.Context, id uint64) error
}

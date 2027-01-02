package domain

import (
	"context"

	"github.com/google/uuid"
)

type BookRepository interface {
	Save(ctx context.Context, book *Book) error

	FindByID(ctx context.Context, id uuid.UUID) (*Book, error)

	FindAll(ctx context.Context) ([]*Book, error)

	DeleteByID(ctx context.Context, id uuid.UUID) error
}
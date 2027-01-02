package domain

import "errors"

var (
	ErrEmptyTitle       = errors.New("title cannot be empty")
	ErrInvalidTitle     = errors.New("invalid title")
	ErrAlreadyCompleted = errors.New("todo already completed")
	ErrTodoNotFound     = errors.New("todo not found")
)

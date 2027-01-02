package domain

import "errors"

var (
	ErrEmptyTitle = errors.New(
		"book title must not be empty",
	)

	ErrEmptyAuthor = errors.New(
		"book author must not be empty",
	)

	ErrInvalidBookID = errors.New(
		"book ID is invalid",
	)

	ErrBookNotFound = errors.New(
		"book not found",
	)
)
package domain

import "strings"

type Todo struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	Completed   bool   `json:"completed"`
}

func NewTodo(title string) (*Todo, error) {
	title = strings.TrimSpace(title)

    if title == "" {
        return nil, ErrEmptyTitle
    }

	return &Todo{
		Title:     title,
		Completed: false,
	}, nil
}

func (t *Todo) ReTitle(title string) error {
	title = strings.TrimSpace(title)

    if title == "" {
        return ErrEmptyTitle
    }

	t.Title = title
	return nil
}

func (t *Todo) Complete() error {
	if t.Completed {
		return ErrAlreadyCompleted
	}

	t.Completed = true
	return nil
}
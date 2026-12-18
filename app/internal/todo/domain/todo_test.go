package domain

import (
    "errors"
    "testing"
)

func TestNewTodo(t *testing.T) {
    todo, err := NewTodo("  Goを学ぶ  ")
    if err != nil || todo.Title != "Goを学ぶ" || todo.Completed {
        t.Fatalf("unexpected todo: todo=%+v err=%v", todo, err)
    }
    if _, err := NewTodo("   "); !errors.Is(err, ErrEmptyTitle) {
        t.Fatalf("expected ErrEmptyTitle, got %v", err)
    }
}

func TestComplete(t *testing.T) {
    todo, _ := NewTodo("テスト")
    if err := todo.Complete(); err != nil || !todo.Completed {
        t.Fatalf("failed to complete todo: %v", err)
    }
    if err := todo.Complete(); !errors.Is(err, ErrAlreadyCompleted) {
        t.Fatalf("expected ErrAlreadyCompleted, got %v", err)
    }
}

func TestReTitle(t *testing.T) {
    todo, _ := NewTodo("元のタイトル")
    if err := todo.ReTitle("  新しいタイトル "); err != nil || todo.Title != "新しいタイトル" {
        t.Fatalf("unexpected ReTitle: todo=%+v err=%v", todo, err)
    }
    if err := todo.ReTitle(" "); !errors.Is(err, ErrEmptyTitle) || todo.Title != "新しいタイトル" {
        t.Fatalf("invalid ReTitle changed todo: todo=%+v err=%v", todo, err)
    }
}

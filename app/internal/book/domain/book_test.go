package domain

import (
    "errors"
    "testing"

    "github.com/google/uuid"
)

func TestNewBook(t *testing.T) {
    book, err := NewBook(" Go言語入門 ", " 山田太郎 ")
    if err != nil { t.Fatalf("NewBook: %v", err) }
    if book.ID() == uuid.Nil { t.Fatal("expected non-nil UUID") }
    if book.ID().Version() != 7 { t.Fatalf("expected UUID v7, got v%d", book.ID().Version()) }
    if book.Title() != "Go言語入門" { t.Errorf("title = %q", book.Title()) }
    if book.Author() != "山田太郎" { t.Errorf("author = %q", book.Author()) }
}

func TestNewBookInvalidFields(t *testing.T) {
    tests := []struct { name, title, author string; want error }{
        {"empty title", "  ", "著者", ErrEmptyTitle},
        {"empty author", "書籍", "  ", ErrEmptyAuthor},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            book, err := NewBook(tt.title, tt.author)
            if !errors.Is(err, tt.want) { t.Fatalf("expected %v, got %v", tt.want, err) }
            if book != nil { t.Fatalf("expected nil book, got %+v", book) }
        })
    }
}

func TestNewBookGeneratesUniqueIDs(t *testing.T) {
    first, err := NewBook("書籍", "著者")
    if err != nil { t.Fatal(err) }
    second, err := NewBook("書籍", "著者")
    if err != nil { t.Fatal(err) }
    if first.ID() == second.ID() { t.Fatal("two books have the same UUID") }
}

func TestReconstructBook(t *testing.T) {
    id, err := uuid.NewV7()
    if err != nil { t.Fatal(err) }
    book, err := ReconstructBook(id, " 書籍 ", " 著者 ")
    if err != nil { t.Fatal(err) }
    if book.ID() != id { t.Errorf("ID changed during reconstruction") }
    if book.Title() != "書籍" || book.Author() != "著者" { t.Errorf("unexpected reconstructed book: %q, %q", book.Title(), book.Author()) }
}

func TestReconstructBookInvalid(t *testing.T) {
    id, err := uuid.NewV7()
    if err != nil { t.Fatal(err) }
    tests := []struct { name string; id uuid.UUID; title, author string; want error }{
        {"nil ID", uuid.Nil, "書籍", "著者", ErrInvalidBookID},
        {"empty title", id, " ", "著者", ErrEmptyTitle},
        {"empty author", id, "書籍", " ", ErrEmptyAuthor},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            book, err := ReconstructBook(tt.id, tt.title, tt.author)
            if !errors.Is(err, tt.want) { t.Fatalf("expected %v, got %v", tt.want, err) }
            if book != nil { t.Fatalf("expected nil book, got %+v", book) }
        })
    }
}

func TestChangeTitle(t *testing.T) {
    book, err := NewBook("元のタイトル", "著者")
    if err != nil { t.Fatal(err) }
    id := book.ID()
    if err := book.ChangeTitle(" 新しいタイトル "); err != nil { t.Fatal(err) }
    if book.Title() != "新しいタイトル" { t.Errorf("title = %q", book.Title()) }
    if err := book.ChangeTitle("  "); !errors.Is(err, ErrEmptyTitle) { t.Errorf("expected ErrEmptyTitle, got %v", err) }
    if book.Title() != "新しいタイトル" || book.ID() != id { t.Fatal("invalid update changed book") }
}

func TestChangeAuthor(t *testing.T) {
    book, err := NewBook("書籍", "元の著者")
    if err != nil { t.Fatal(err) }
    id := book.ID()
    if err := book.ChangeAuthor(" 新しい著者 "); err != nil { t.Fatal(err) }
    if book.Author() != "新しい著者" { t.Errorf("author = %q", book.Author()) }
    if err := book.ChangeAuthor("  "); !errors.Is(err, ErrEmptyAuthor) { t.Errorf("expected ErrEmptyAuthor, got %v", err) }
    if book.Author() != "新しい著者" || book.ID() != id { t.Fatal("invalid update changed book") }
}

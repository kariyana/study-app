package domain

import (
	"strings"

	"github.com/google/uuid"
)

// Bookは書籍を表すエンティティであり、集約ルートです。
type Book struct {
	id     uuid.UUID
	title  string
	author string
}

// NewBookは新しいBookを生成します。
// UUID v7はDomain層で生成します。
func NewBook(title, author string) (*Book, error) {
	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)

	if title == "" {
		return nil, ErrEmptyTitle
	}

	if author == "" {
		return nil, ErrEmptyAuthor
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	return &Book{
		id:     id,
		title:  title,
		author: author,
	}, nil
}

// ReconstructBookはDBから取得した既存のBookを復元します。
// 新しいUUIDは生成せず、既存のIDを使用します。
func ReconstructBook(
	id uuid.UUID,
	title string,
	author string,
) (*Book, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidBookID
	}

	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)

	if title == "" {
		return nil, ErrEmptyTitle
	}

	if author == "" {
		return nil, ErrEmptyAuthor
	}

	return &Book{
		id:     id,
		title:  title,
		author: author,
	}, nil
}

// IDはBookの識別子を返します。
func (b *Book) ID() uuid.UUID {
	return b.id
}

// Titleは書籍タイトルを返します。
func (b *Book) Title() string {
	return b.title
}

// Authorは著者名を返します。
func (b *Book) Author() string {
	return b.author
}

// ChangeTitleは書籍タイトルを変更します。
func (b *Book) ChangeTitle(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return ErrEmptyTitle
	}

	b.title = title

	return nil
}

// ChangeAuthorは著者名を変更します。
func (b *Book) ChangeAuthor(author string) error {
	author = strings.TrimSpace(author)

	if author == "" {
		return ErrEmptyAuthor
	}

	b.author = author

	return nil
}
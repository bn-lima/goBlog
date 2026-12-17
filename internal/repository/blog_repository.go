package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BlogRepository struct {
	Pool *pgxpool.Pool
}

type BlogFields struct {
	ID        uint64
	Title     string
	Content   string
	Author    uint64
	CreatedAt time.Time
}

func (h *BlogRepository) CreateBlog(ctx context.Context, title, content string, author uint64) (*BlogFields, error) {

	createdBlog := BlogFields{}

	err := h.Pool.QueryRow(
		ctx,
		`INSERT INTO blogs (title, content, author)
		VALUES ($1, $2, $3)
		RETURNING id, title, content, author, created_at`,
		title,
		content,
		author,
	).Scan(
		&createdBlog.ID,
		&createdBlog.Title,
		&createdBlog.Content,
		&createdBlog.Author,
		&createdBlog.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &createdBlog, nil
}

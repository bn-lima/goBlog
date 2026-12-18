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
	ID             uint64
	Title          string
	Content        string
	Author         uint64
	AuthorUsername string
	CreatedAt      time.Time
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

func (h *BlogRepository) GetUsernameByID(ctx context.Context, id uint64) (string, error) {

	var username string

	err := h.Pool.QueryRow(
		ctx,
		`SELECT username FROM users WHERE id=$1`,
		id,
	).Scan(&username)

	if err != nil {
		return "", err
	}

	return username, nil

}

func (h *BlogRepository) BlogsList(ctx context.Context) ([]BlogFields, error) {

	rows, err := h.Pool.Query(
		ctx,
		`SELECT id, title, content, created_at, author FROM blogs`,
	)

	if err != nil {
		return nil, err
	}

	blogsList := []BlogFields{}

	for rows.Next() {

		blog := BlogFields{}

		err := rows.Scan(
			&blog.ID,
			&blog.Title,
			&blog.Content,
			&blog.CreatedAt,
			&blog.Author,
		)

		if err != nil {
			return nil, err
		}

		username, err := h.GetUsernameByID(ctx, blog.Author)

		if err != nil {
			return nil, err
		}

		blog.AuthorUsername = username

		blogsList = append(blogsList, blog)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return blogsList, nil
}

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

func (h *BlogRepository) GetTotalBlogs(ctx context.Context) (int, error) {

	var totalBlogs int

	err := h.Pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM blogs`,
	).Scan(&totalBlogs)

	if err != nil {
		return 0, err
	}

	return totalBlogs, nil

}

func (h *BlogRepository) BlogsList(ctx context.Context, limit, offset int) ([]BlogFields, error) {

	rows, err := h.Pool.Query(
		ctx,
		`SELECT b.id, b.title, b.content, b.created_at, b.author, u.username FROM blogs AS b
		JOIN users AS u ON b.author = u.id
		LIMIT $1 OFFSET $2`,
		limit, offset,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	blogsList := []BlogFields{}

	for rows.Next() {

		blog := BlogFields{}

		err := rows.Scan(
			&blog.ID,
			&blog.Title,
			&blog.Content,
			&blog.CreatedAt,
			&blog.Author,
			&blog.AuthorUsername,
		)

		if err != nil {
			return nil, err
		}

		blogsList = append(blogsList, blog)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return blogsList, nil
}

func (h *BlogRepository) IsBlogOwner(ctx context.Context, blogId, userId uint64) (bool, error) {
	var authorId uint64

	err := h.Pool.QueryRow(
		ctx,
		`SELECT author FROM blogs WHERE id=$1`,
		blogId,
	).Scan(&authorId)

	if err != nil {
		return false, err
	}

	if authorId == userId {
		return true, nil
	}

	return false, nil
}

func (h *BlogRepository) BlogDetail(ctx context.Context, blogId uint64) (*BlogFields, error) {

	blog := BlogFields{}

	err := h.Pool.QueryRow(
		ctx,
		`SELECT b.id, b.title, b.content, b.author, b.created_at, u.username FROM blogs AS b
		JOIN users AS u ON b.author=u.id
		WHERE b.id=$1`,
		blogId,
	).Scan(
		&blog.ID,
		&blog.Title,
		&blog.Content,
		&blog.Author,
		&blog.CreatedAt,
		&blog.AuthorUsername,
	)

	if err != nil {
		return nil, err
	}

	return &blog, nil
}

func (h *BlogRepository) DeleteBlog(ctx context.Context, blogId uint64) error {
	_, err := h.Pool.Exec(
		ctx,
		`DELETE FROM blogs WHERE id=$1`,
		blogId,
	)

	if err != nil {
		return err
	}

	return nil
}

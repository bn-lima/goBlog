package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	Pool *pgxpool.Pool
}

func (s *UserRepository) RegisterUser(ctx context.Context, username, email, password string) error {
	if _, err := s.Pool.Exec(
		ctx,

		`INSERT INTO users (username, email, password)
		VALUES ($1, $2, $3)`,
		username, email, password,
	); err != nil {
		return err
	}

	return nil
}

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

func (s *UserRepository) UserExists(ctx context.Context, email, username string) (bool, bool, error) {

	var emailExists, usernameExists bool

	err := s.Pool.QueryRow(
		ctx,
		`SELECT
			EXISTS (SELECT 1 FROM users WHERE email = $1),
			EXISTS (SELECT 1 FROM users WHERE username = $2)
		`,
		email, username,
	).Scan(&emailExists, &usernameExists)

	if err != nil {
		return false, false, err
	}

	return emailExists, usernameExists, nil
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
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

func (s *UserRepository) GetUserId(ctx context.Context, email string) (uint64, error) {

	var userID int64

	if err := s.Pool.QueryRow(
		ctx,
		`SELECT id FROM users WHERE email=$1`,
		email,
	).Scan(&userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errors.New("user with this email does not exist")
		}
		return 0, err
	}

	return uint64(userID), nil
}

func (s *UserRepository) CheckPassword(ctx context.Context, userId uint64, password string) error {

	var userPassword string

	if err := s.Pool.QueryRow(
		ctx,
		`SELECT password FROM users WHERE id=$1`,
		userId,
	).Scan(&userPassword); err != nil {
		return err
	}

	return bcrypt.CompareHashAndPassword([]byte(userPassword), []byte(password))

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

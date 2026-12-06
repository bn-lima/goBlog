package handler

import (
	"errors"

	"github.com/bn-lima/goBlog/internal/repository"
	"github.com/bn-lima/goBlog/internal/service"
	"github.com/bn-lima/goBlog/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserHandler struct {
	DB *pgxpool.Pool
}

type RegisterUserRequest struct {
	Username        string `json:"username" validate:"required,max=150,min=10"`
	Email           string `json:"email" validate:"required,email"`
	Password        string `json:"password" validate:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

func (h *UserHandler) RegisterUser(c fiber.Ctx) error {

	var user RegisterUserRequest

	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid body",
		})
	}

	if errs := validator.Validate(user); errs != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors": errs,
		})
	}

	hashedPassword, err := service.HashPassword(user.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err,
		})
	}

	userRepository := repository.UserRepository{
		Pool: h.DB,
	}

	conflictFields := map[string]string{}

	if email, username, err := userRepository.UserExists(c.Context(), user.Email, user.Username); err != nil {
		return c.SendStatus(500)

	} else {

		if email {
			conflictFields["email"] = "this email is already used"
		}

		if username {
			conflictFields["username"] = "this username is already used"
		}

		if len(conflictFields) > 0 {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"errors": conflictFields,
			})
		}
	}

	err = userRepository.RegisterUser(
		c.Context(),
		user.Username, user.Email, string(hashedPassword),
	)

	var pgErr *pgconn.PgError

	if err != nil {

		if errors.As(err, &pgErr) {

			if pgErr.Code == "23505" {
				return c.SendStatus(409)
			}
		}
		return c.SendStatus(500)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "account created successfully",
	})
}

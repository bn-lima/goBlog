package handler

import (
	"errors"
	"strconv"

	"github.com/bn-lima/goBlog/internal/repository"
	"github.com/bn-lima/goBlog/internal/service"
	"github.com/bn-lima/goBlog/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	UserRepository *repository.UserRepository
	RedisClient    *redis.Client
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

	userRepository := h.UserRepository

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

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"min=8,max=72,required"`
}

func (h *UserHandler) LoginUser(c fiber.Ctx) error {

	user := UserLoginRequest{}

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

	userRepository := h.UserRepository

	userId, err := userRepository.GetUserId(c.Context(), user.Email)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid email or password",
			})
		}
		return c.SendStatus(500)
	}

	if err := userRepository.CheckPassword(c.Context(), userId, user.Password); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid credentials",
			})
		}
		return c.SendStatus(500)
	}

	accessToken, refreshToken, err := service.GenerateJWT(userId)

	if err != nil {
		return c.SendStatus(500)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"refresh_token": refreshToken,
	})

}

func (h *UserHandler) IsAuthenticated(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "you are authenticated",
	})
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *UserHandler) Refresh(c fiber.Ctx) error {

	var refreshTokenRequest RefreshTokenRequest

	if err := c.Bind().Body(&refreshTokenRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid body",
		})
	}

	if err := validator.Validate(refreshTokenRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err,
		})
	}

	stringUserId, err := service.ValidateRefreshToken(refreshTokenRequest.RefreshToken)

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	exists, err := service.IsTokenRevoked(
		c.Context(),
		refreshTokenRequest.RefreshToken,
		h.RedisClient,
	)

	if err != nil {

		switch {

		case errors.Is(err, service.ErrInvalidTokenID),
			errors.Is(err, service.ErrInvalidTokenIssuer),
			errors.Is(err, service.ErrInvalidToken):
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.SendStatus(500)
	}

	if exists {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "This token has already been revoked",
		})
	}

	userId, convErr := strconv.ParseUint(stringUserId, 10, 64)

	if convErr != nil {
		return c.SendStatus(500)
	}

	if accessToken, err := service.GenerateNewAccessToken(userId); err != nil {
		return c.SendStatus(500)
	} else {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"access_token": accessToken,
		})
	}

}

func (h *UserHandler) RevokeRefreshToken(c fiber.Ctx) error {
	var refreshToken RefreshTokenRequest

	if err := c.Bind().Body(&refreshToken); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid body",
		})
	}

	if err := validator.Validate(refreshToken); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err,
		})
	}

	exists, err := service.IsTokenRevoked(
		c.Context(),
		refreshToken.RefreshToken,
		h.RedisClient,
	)

	if err != nil {

		switch {

		case errors.Is(err, service.ErrInvalidTokenID),
			errors.Is(err, service.ErrInvalidTokenIssuer),
			errors.Is(err, service.ErrInvalidToken):
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.SendStatus(500)
	}

	if exists {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "This token has already been revoked",
		})
	}

	if err := service.RevokeRefreshToken(c.Context(), refreshToken.RefreshToken, h.RedisClient); err != nil {
		return c.SendStatus(500)
	}

	return c.SendStatus(204)

}

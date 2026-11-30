package handler

import (
	"github.com/bn-lima/goBlog/internal/validator"
	"github.com/gofiber/fiber/v3"
)

type RegisterUserRequest struct {
	Username        string `json:"username" validate:"required,max=150,min=10"`
	Email           string `json:"email" validate:"required,email"`
	Password        string `json:"password" validate:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

func RegisterUser(c fiber.Ctx) error {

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

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "account created successfully",
	})
}

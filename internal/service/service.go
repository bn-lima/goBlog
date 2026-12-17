package service

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) ([]byte, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	return hashedPassword, nil
}

func GetFormatedAccessToken(c fiber.Ctx) string {

	accessToken := c.Get("Authorization")

	formatedAccessToken := strings.Split(accessToken, " ")[1]

	return formatedAccessToken

}

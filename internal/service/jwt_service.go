package service

import (
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenClaims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID uint64) (string, string, error) {

	jwtSecret := os.Getenv("JWT_SECRET")

	accessClaims := TokenClaims{
		TokenType: "access_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)

	tokenString, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", "", err
	}

	refreshClaims := TokenClaims{
		TokenType: "refresh_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}

	refresh := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)

	refreshString, err := refresh.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", "", err
	}

	return tokenString, refreshString, nil
}

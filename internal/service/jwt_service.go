package service

import (
	"errors"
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

func GenerateNewAccessToken(userId uint64) (string, error) {

	claims := TokenClaims{

		TokenType: "access_token",

		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userId, 10),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		return "", err
	}

	return accessToken, nil

}

func ValidateRefreshToken(refreshToken string) (string, error) {
	claims := &TokenClaims{}

	token, err := jwt.ParseWithClaims(
		refreshToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("invalid signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
	)

	if err != nil {
		return "", errors.New("invalid refresh_token")
	}

	if !token.Valid {
		return "", errors.New("invalid refresh_token")
	}

	if claims.TokenType != "refresh_token" {
		return "", errors.New("invalid token type")
	}

	return claims.Subject, nil
}
